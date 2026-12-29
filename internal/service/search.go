package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

type SearchSource interface {
	SearchRevision(context.Context) (string, error)
	Search(context.Context, model.SearchFilter) ([]model.SearchHotel, error)
}

type SearchService struct {
	source SearchSource
	cache  *redis.Client
}

func NewSearchService(source SearchSource, client *redis.Client) *SearchService {
	return &SearchService{source: source, cache: client}
}

func (s *SearchService) load(ctx context.Context, f model.SearchFilter) ([]byte, error) {
	hotels, err := s.source.Search(ctx, f)
	if err != nil {
		return nil, err
	}
	return json.Marshal(hotels)
}

func (s *SearchService) Search(ctx context.Context, f model.SearchFilter) ([]byte, string, error) {
	bypass := func() ([]byte, string, error) {
		data, err := s.load(ctx, f)
		return data, "BYPASS", err
	}
	if s.cache == nil {
		return bypass()
	}
	revision, err := s.source.SearchRevision(ctx)
	if err != nil {
		return nil, "", err
	}
	params, err := json.Marshal(f)
	if err != nil {
		return nil, "", err
	}
	key := fmt.Sprintf("hotels:v1:{%s:%x}", revision, sha256.Sum256(params))
	data, err := s.cache.Get(ctx, key).Bytes()
	if err == nil && json.Valid(data) && len(data) > 0 && data[0] == '[' {
		return data, "HIT", nil
	}
	if err != nil && err != redis.Nil {
		return bypass()
	}
	data, err = s.load(ctx, f)
	if err != nil {
		return nil, "", err
	}
	if err := s.cache.Set(ctx, key, data, 30*time.Second).Err(); err != nil {
		return data, "BYPASS", nil
	}
	return data, "MISS", nil
}
