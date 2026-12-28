package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Rikitick/hotel-booking-api/internal/service"
)

func TestUserRejectsInvalidPatchBeforeDB(t *testing.T) {
	h := NewUserHandler(service.NewUserService(nil))
	for _, body := range []string{
		`{}`, `{"role":"admin"}`, `{"email":"bad"}`, `{"first_name":null}`,
		`{"password_hash":"abc"}`, `{"password":""}`, `{"last_name":" "}`, `{`,
	} {
		r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/1", strings.NewReader(body))
		r.SetPathValue("id", "1")
		w := httptest.NewRecorder()
		h.Update(w, r)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s returned %d", body, w.Code)
		}
	}
}
