package service

import (
	"context"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

func FindBookingRoom(b *model.Booking, id int64) (*model.BookingRoom, error) {
	for i := range b.Rooms {
		if b.Rooms[i].RoomID == id {
			return &b.Rooms[i], nil
		}
	}
	return nil, ErrNotFound
}

func changeRoom(b *model.Booking, oldID, newID int64) error {
	if oldID != 0 {
		if _, err := FindBookingRoom(b, oldID); err != nil {
			return err
		}
	}
	if b.Status == "cancelled" || b.Status == "completed" {
		return ErrInvalidInput
	}
	if newID != 0 && newID != oldID {
		if _, err := FindBookingRoom(b, newID); err == nil {
			return ErrInvalidInput
		}
	}
	if oldID == 0 {
		b.Rooms = append(b.Rooms, model.BookingRoom{RoomID: newID})
		return nil
	}
	for i, room := range b.Rooms {
		if room.RoomID != oldID {
			continue
		}
		if newID == 0 {
			if len(b.Rooms) == 1 {
				return ErrInvalidInput
			}
			b.Rooms = append(b.Rooms[:i], b.Rooms[i+1:]...)
		} else if oldID != newID {
			b.Rooms[i] = model.BookingRoom{RoomID: newID}
		}
		return nil
	}
	return ErrNotFound
}

func (s *BookingService) ChangeRoom(ctx context.Context, id, oldID, newID int64) (*model.BookingRoom, error) {
	if id <= 0 || oldID < 0 || newID < 0 || (oldID == 0 && newID == 0) {
		return nil, ErrInvalidInput
	}
	b, err := s.repo.Edit(ctx, id, func(b *model.Booking) error {
		return changeRoom(b, oldID, newID)
	})
	if err != nil || newID == 0 {
		return nil, bookingError(err)
	}
	return FindBookingRoom(b, newID)
}
