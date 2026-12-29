package events

import (
	"fmt"
	"os"
)

const Topic = "hotel.booking.status.v1"

func Broker() string {
	if addr := os.Getenv("KAFKA_BROKER"); addr != "" {
		return addr
	}
	return "127.0.0.1:9092"
}

type Event struct {
	ID        int64  `json:"event_id"`
	BookingID int64  `json:"booking_id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	Hotel     string `json:"hotel"`
	Status    string `json:"status"`
	CheckIn   string `json:"check_in"`
	CheckOut  string `json:"check_out"`
	Total     string `json:"total_price"`
}

func (e Event) Message() (string, error) {
	if e.Email == "" || e.BookingID <= 0 || e.ID <= 0 {
		return "", fmt.Errorf("incomplete booking event")
	}
	var action string
	switch e.Status {
	case "confirmed":
		action = "подтверждена"
	case "cancelled":
		action = "отменена"
	default:
		return "", fmt.Errorf("unknown booking status")
	}
	text := fmt.Sprintf("%s, бронь №%d в отеле %s %s. Заезд %s, выезд %s.",
		e.FirstName, e.BookingID, e.Hotel, action, e.CheckIn, e.CheckOut)
	if e.Status == "confirmed" {
		text += " К оплате наличными при заселении: " + e.Total + "."
	}
	return text, nil
}
