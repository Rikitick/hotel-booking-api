package events

import (
	"strings"
	"testing"
)

func TestNotificationText(t *testing.T) {
	e := Event{ID: 1, BookingID: 2, Email: "test@example.org", FirstName: "Иван",
		Hotel: "Отель", Status: "confirmed", Total: "200.00"}
	body, err := e.Message()
	if err != nil || !strings.Contains(body, "подтверждена") || !strings.Contains(body, e.Total) {
		t.Fatal(body, err)
	}
	e.Status = "cancelled"
	body, err = e.Message()
	if err != nil || !strings.Contains(body, "отменена") || strings.Contains(body, "К оплате") {
		t.Fatal(body, err)
	}
}
