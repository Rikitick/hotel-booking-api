package service

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/repository"
)

type BookingService struct {
	repo *repository.BookingRepository
}

func NewBookingService(repo *repository.BookingRepository) *BookingService {
	return &BookingService{repo: repo}
}

func bookingError(err error) error {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case errors.Is(err, repository.ErrBookingInput):
		return ErrInvalidInput
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503", "23505", "23514", "22003":
			return ErrInvalidInput
		}
	}
	return err
}

func validStay(start, end string) bool {
	a, err := time.Parse(time.DateOnly, start)
	if err != nil || a.Year() < 1 {
		return false
	}
	b, err := time.Parse(time.DateOnly, end)
	return err == nil && b.After(a)
}

func (s *BookingService) Create(ctx context.Context, in model.CreateBooking) (*model.Booking, error) {
	if in.UserID <= 0 || in.HotelID <= 0 || len(in.RoomIDs) == 0 || !validStay(in.CheckIn, in.CheckOut) {
		return nil, ErrInvalidInput
	}
	seen := make(map[int64]bool)
	for _, id := range in.RoomIDs {
		if id <= 0 || seen[id] {
			return nil, ErrInvalidInput
		}
		seen[id] = true
	}
	b, err := s.repo.Edit(ctx, 0, func(b *model.Booking) error {
		b.UserID, b.HotelID = in.UserID, in.HotelID
		b.CheckIn, b.CheckOut, b.Status = in.CheckIn, in.CheckOut, "confirmed"
		for _, id := range in.RoomIDs {
			b.Rooms = append(b.Rooms, model.BookingRoom{RoomID: id})
		}
		return nil
	})
	return b, bookingError(err)
}

func (s *BookingService) Get(ctx context.Context, id int64) (*model.Booking, error) {
	b, err := s.repo.Get(ctx, id)
	return b, bookingError(err)
}

func (s *BookingService) List(ctx context.Context, userID int64) ([]model.Booking, error) {
	return s.repo.List(ctx, userID)
}

func (s *BookingService) Delete(ctx context.Context, id int64) error {
	return bookingError(s.repo.Delete(ctx, id))
}

func (s *BookingService) Update(ctx context.Context, id int64, in model.UpdateBooking) (*model.Booking, error) {
	if id <= 0 || in == (model.UpdateBooking{}) {
		return nil, ErrInvalidInput
	}
	if in.Status != nil && (*in.Status != "cancelled" || in.CheckIn != nil || in.CheckOut != nil) {
		return nil, ErrInvalidInput
	}
	b, err := s.repo.Edit(ctx, id, func(b *model.Booking) error {
		if in.Status != nil && b.Status != "completed" {
			b.Status = "cancelled"
			return nil
		}
		if b.Status == "cancelled" || b.Status == "completed" {
			return ErrInvalidInput
		}
		start, end := b.CheckIn, b.CheckOut
		if in.CheckIn != nil {
			b.CheckIn = *in.CheckIn
		}
		if in.CheckOut != nil {
			b.CheckOut = *in.CheckOut
		}
		if !validStay(b.CheckIn, b.CheckOut) {
			return ErrInvalidInput
		}
		if start != b.CheckIn || end != b.CheckOut {
			for i := range b.Rooms {
				b.Rooms[i].Price = ""
			}
		}
		return nil
	})
	return b, bookingError(err)
}
