package service

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/repository"
)

type RoomPriceService struct {
	repo *repository.RoomPriceRepository
}

func NewRoomPriceService(
	repo *repository.RoomPriceRepository,
) *RoomPriceService {
	return &RoomPriceService{repo: repo}
}

var roomPricePattern = regexp.MustCompile(`^[0-9]{1,8}(\.[0-9]{1,2})?$`)

func validRoomPriceDate(date string) bool {
	t, err := time.Parse(time.DateOnly, date)
	return err == nil && t.Year() > 0
}

func roomPriceError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503", "23505", "23514":
			return ErrInvalidInput
		}
	}

	return err
}

func (s *RoomPriceService) Create(
	ctx context.Context,
	req model.CreateRoomPriceRequest,
) (*model.RoomPrice, error) {
	if req.RoomTypeID <= 0 ||
		!roomPricePattern.MatchString(req.Price) ||
		!validRoomPriceDate(req.Date) {
		return nil, ErrInvalidInput
	}

	rt, err := s.repo.Create(ctx, req)

	return rt, roomPriceError(err)
}

func (s *RoomPriceService) GetByID(
	ctx context.Context,
	id int64,
) (*model.RoomPrice, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	rt, err := s.repo.GetByID(ctx, id)

	return rt, roomPriceError(err)
}

func (s *RoomPriceService) GetAll(
	ctx context.Context,
) ([]model.RoomPrice, error) {
	return s.repo.GetAll(ctx)
}

func (s *RoomPriceService) Update(
	ctx context.Context,
	id, version int64,
	req model.UpdateRoomPriceRequest,
) (*model.RoomPrice, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	if req.RoomTypeID == nil &&
		req.Date == nil && req.Price == nil {
		return nil, ErrInvalidInput
	}

	if req.RoomTypeID != nil && *req.RoomTypeID <= 0 {
		return nil, ErrInvalidInput
	}

	if req.Date != nil && !validRoomPriceDate(*req.Date) {
		return nil, ErrInvalidInput
	}

	if req.Price != nil && !roomPricePattern.MatchString(*req.Price) {
		return nil, ErrInvalidInput
	}

	rt, err := s.repo.Update(ctx, id, version, req)

	return rt, roomPriceError(err)
}

func (s *RoomPriceService) Delete(
	ctx context.Context,
	id, version int64,
) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	err := s.repo.Delete(ctx, id, version)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	return err
}
