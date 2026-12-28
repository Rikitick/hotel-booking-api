package service

import (
	"testing"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

func TestStayDates(t *testing.T) {
	if !validStay("2028-02-29", "2028-03-01") || validStay("2027-02-29", "2027-03-01") ||
		validStay("2027-01-01", "2027-01-01") || validStay("2027-01-03", "2027-01-01") {
		t.Fatal("invalid stay validation")
	}
}

func TestBookingRoomChanges(t *testing.T) {
	b := &model.Booking{Status: "confirmed", Rooms: []model.BookingRoom{{RoomID: 2, Price: "10.00"}}}
	if changeRoom(b, 2, 0) != ErrInvalidInput || changeRoom(b, 0, 2) != ErrInvalidInput ||
		changeRoom(b, 3, 0) != ErrNotFound {
		t.Fatal("invalid removal or duplicate accepted")
	}
	if changeRoom(b, 0, 3) != nil || changeRoom(b, 3, 4) != nil || b.Rooms[1].Price != "" || b.Rooms[0].Price != "10.00" {
		t.Fatal("unexpected repricing")
	}
	b.Status = "cancelled"
	if changeRoom(b, 2, 0) != ErrInvalidInput {
		t.Fatal("changed cancelled booking")
	}
}
