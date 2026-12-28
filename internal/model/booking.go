package model

import "time"

type BookingRoom struct {
	BookingID int64  `json:"booking_id"`
	RoomID    int64  `json:"room_id"`
	Price     string `json:"price"`
}

type Booking struct {
	ID         int64         `json:"id"`
	UserID     int64         `json:"user_id"`
	HotelID    int64         `json:"hotel_id"`
	CheckIn    string        `json:"check_in"`
	CheckOut   string        `json:"check_out"`
	Status     string        `json:"status"`
	TotalPrice string        `json:"total_price"`
	CreatedAt  time.Time     `json:"created_at"`
	Rooms      []BookingRoom `json:"rooms"`
}

type CreateBooking struct {
	UserID   int64   `json:"user_id"`
	HotelID  int64   `json:"hotel_id"`
	CheckIn  string  `json:"check_in"`
	CheckOut string  `json:"check_out"`
	RoomIDs  []int64 `json:"room_ids"`
}

type UpdateBooking struct {
	CheckIn  *string `json:"check_in"`
	CheckOut *string `json:"check_out"`
	Status   *string `json:"status"`
}

type BookingRoomInput struct {
	RoomID int64 `json:"room_id"`
}
