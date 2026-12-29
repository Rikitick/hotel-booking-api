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

type RoomService struct {
	repo *repository.RoomRepository
}

func NewRoomService(
	repo *repository.RoomRepository,
) *RoomService {
	return &RoomService{repo: repo}
}

func validRoomNumber(number string) bool {
	return !strings.ContainsRune(number, 0) && strings.TrimSpace(number) != "" &&
		utf8.RuneCountInString(number) <= 20
}

func roomError(err error) error {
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

func (s *RoomService) Create(
	ctx context.Context,
	req model.CreateRoomRequest,
) (*model.Room, error) {
	if req.RoomTypeID <= 0 ||
		!validRoomNumber(req.Number) {
		return nil, ErrInvalidInput
	}

	rt, err := s.repo.Create(ctx, req)

	return rt, roomError(err)
}

func (s *RoomService) GetByID(
	ctx context.Context,
	id int64,
) (*model.Room, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	rt, err := s.repo.GetByID(ctx, id)

	return rt, roomError(err)
}

func (s *RoomService) GetAll(
	ctx context.Context,
) ([]model.Room, error) {
	return s.repo.GetAll(ctx)
}

func (s *RoomService) Update(
	ctx context.Context,
	id, version int64,
	req model.UpdateRoomRequest,
) (*model.Room, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	if req.RoomTypeID == nil &&
		req.Number == nil {
		return nil, ErrInvalidInput
	}

	if req.RoomTypeID != nil && *req.RoomTypeID <= 0 {
		return nil, ErrInvalidInput
	}

	if req.Number != nil && !validRoomNumber(*req.Number) {
		return nil, ErrInvalidInput
	}

	rt, err := s.repo.Update(ctx, id, version, req)

	return rt, roomError(err)
}

func (s *RoomService) Delete(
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
