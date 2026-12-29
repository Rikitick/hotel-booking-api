package service

import (
	"context"
	"encoding/json"
	"time"
)

func (s *HotelService) Card(ctx context.Context, id int64) (json.RawMessage, error) {
	data, err := s.repo.Card(ctx, id)
	return data, bookingError(err)
}

func (s *HotelService) Availability(ctx context.Context, id, typeID int64, date, start, end string) (json.RawMessage, error) {
	if date != "" {
		day, err := time.Parse(time.DateOnly, date)
		if err != nil || start != "" || end != "" {
			return nil, ErrInvalidInput
		}
		start, end = date, day.AddDate(0, 0, 1).Format(time.DateOnly)
	}
	if !validStay(start, end) {
		return nil, ErrInvalidInput
	}
	data, err := s.repo.Availability(ctx, id, typeID, start, end)
	return data, bookingError(err)
}
