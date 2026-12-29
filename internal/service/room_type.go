package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/repository"
)

type RoomTypeService struct {
	repo *repository.RoomTypeRepository
}

func NewRoomTypeService(
	repo *repository.RoomTypeRepository,
) *RoomTypeService {
	return &RoomTypeService{repo: repo}
}

func validRoomTypeName(name string) bool {
	return strings.TrimSpace(name) != "" &&
		utf8.RuneCountInString(name) <= 100
}

func roomTypeError(err error) error {
	if errors.Is(err, repository.ErrBookingInput) {
		return ErrInvalidInput
	}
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

func (s *RoomTypeService) Create(
	ctx context.Context,
	req model.CreateRoomTypeRequest,
) (*model.RoomType, error) {
	if req.HotelID <= 0 ||
		req.Capacity <= 0 ||
		!validRoomTypeName(req.Name) {
		return nil, ErrInvalidInput
	}

	rt, err := s.repo.Create(ctx, req)

	return rt, roomTypeError(err)
}

func (s *RoomTypeService) GetByID(
	ctx context.Context,
	id int64,
) (*model.RoomType, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	rt, err := s.repo.GetByID(ctx, id)

	return rt, roomTypeError(err)
}

func (s *RoomTypeService) GetAll(
	ctx context.Context,
) ([]model.RoomType, error) {
	return s.repo.GetAll(ctx)
}

func (s *RoomTypeService) Update(
	ctx context.Context,
	id, version int64,
	req model.UpdateRoomTypeRequest,
) (*model.RoomType, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	if req.HotelID == nil &&
		req.Name == nil &&
		req.Capacity == nil &&
		!req.DescriptionSet {
		return nil, ErrInvalidInput
	}

	if req.HotelID != nil && *req.HotelID <= 0 {
		return nil, ErrInvalidInput
	}

	if req.Name != nil && !validRoomTypeName(*req.Name) {
		return nil, ErrInvalidInput
	}

	if req.Capacity != nil && *req.Capacity <= 0 {
		return nil, ErrInvalidInput
	}

	rt, err := s.repo.Update(ctx, id, version, req)

	return rt, roomTypeError(err)
}

func (s *RoomTypeService) Delete(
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
