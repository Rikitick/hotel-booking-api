package service

import (
	"strings"
	"testing"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

func TestUserChanges(t *testing.T) {
	name, email, password := "Анна", "anna@example.org", "example-password"
	in := model.UserInput{FirstName: &name}
	if _, err := userChanges(in, true); err != ErrInvalidInput {
		t.Fatal("incomplete create accepted")
	}
	update, err := userChanges(in, false)
	if err != nil || update.PasswordHash != nil || update.Email != nil || update.FirstName != &name {
		t.Fatal("unexpected partial update")
	}
	in.LastName, in.Email, in.Password = &name, &email, &password
	a, err := userChanges(in, true)
	if err != nil || a.PasswordHash == nil || !strings.HasPrefix(*a.PasswordHash, "pbkdf2-sha256$") {
		t.Fatal("missing password hash")
	}
	b, err := userChanges(in, true)
	if err != nil || b.PasswordHash == nil || *a.PasswordHash == *b.PasswordHash {
		t.Fatal("expected independent salts")
	}
}
