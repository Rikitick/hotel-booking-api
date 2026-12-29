package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/repository"
)

type HotelService struct {
	repo *repository.HotelRepository
}

func NewHotelService(repo *repository.HotelRepository) *HotelService {
	return &HotelService{
		repo: repo,
	}
}

func validateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}

	if utf8.RuneCountInString(name) > 200 {
		return fmt.Errorf("%w: name is too long", ErrInvalidInput)
	}

	return nil
}

func validateCity(city string) error {
	if strings.TrimSpace(city) == "" {
		return fmt.Errorf("%w: city is required", ErrInvalidInput)
	}

	if utf8.RuneCountInString(city) > 100 {
		return fmt.Errorf("%w: city is too long", ErrInvalidInput)
	}

	return nil
}

func validateAddress(address string) error {
	if strings.TrimSpace(address) == "" {
		return fmt.Errorf("%w: address is required", ErrInvalidInput)
	}

	return nil
}

func validateRating(rating float64) error {
	if math.IsNaN(rating) || rating < 0 || rating > 5 {
		return fmt.Errorf(
			"%w: rating must be between 0 and 5",
			ErrInvalidInput,
		)
	}

	return nil
}

func (s *HotelService) Create(
	ctx context.Context,
	req model.CreateHotelRequest,
) (*model.Hotel, error) {
	if err := validateName(req.Name); err != nil {
		return nil, err
	}

	if err := validateCity(req.City); err != nil {
		return nil, err
	}

	if err := validateAddress(req.Address); err != nil {
		return nil, err
	}

	if err := validateRating(req.Rating); err != nil {
		return nil, err
	}

	return s.repo.Create(ctx, req)
}

func (s *HotelService) GetByID(
	ctx context.Context,
	id int64,
) (*model.Hotel, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: invalid hotel id", ErrInvalidInput)
	}

	hotel, err := s.repo.GetByID(ctx, id)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}

	return hotel, err
}

func (s *HotelService) GetAll(
	ctx context.Context,
) ([]model.Hotel, error) {
	return s.repo.GetAll(ctx)
}

func (s *HotelService) Update(
	ctx context.Context,
	id, version int64,
	req model.UpdateHotelRequest,
) (*model.Hotel, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: invalid hotel id", ErrInvalidInput)
	}

	if req.Name == nil &&
		req.City == nil &&
		req.Address == nil &&
		!req.DescriptionSet &&
		req.Rating == nil {
		return nil, fmt.Errorf("%w: empty update", ErrInvalidInput)
	}

	if req.Name != nil {
		if err := validateName(*req.Name); err != nil {
			return nil, err
		}
	}

	if req.City != nil {
		if err := validateCity(*req.City); err != nil {
			return nil, err
		}
	}

	if req.Address != nil {
		if err := validateAddress(*req.Address); err != nil {
			return nil, err
		}
	}

	if req.Rating != nil {
		if err := validateRating(*req.Rating); err != nil {
			return nil, err
		}
	}

	hotel, err := s.repo.Update(ctx, id, version, req)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}

	return hotel, err
}

func (s *HotelService) Delete(
	ctx context.Context,
	id, version int64,
) error {
	if id <= 0 {
		return fmt.Errorf("%w: invalid hotel id", ErrInvalidInput)
	}

	err := s.repo.Delete(ctx, id, version)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	return err
}
