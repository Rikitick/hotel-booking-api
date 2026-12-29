package handler

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"os"
	"strconv"

	"github.com/Rikitick/hotel-booking-api/internal/service"
)

func Admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := os.Getenv("ADMIN_TOKEN")
		if key == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+key)) != 1 {
			writeError(w, http.StatusForbidden, "admin token required")
			return
		}
		next(w, r)
	}
}

func setVersion(w http.ResponseWriter, version int64) {
	w.Header().Set("ETag", strconv.Quote(strconv.FormatInt(version, 10)))
}

func expectedVersion(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := r.Header.Get("If-Match")
	if raw == "" {
		writeError(w, http.StatusPreconditionRequired, "If-Match required")
		return 0, false
	}
	if len(raw) >= 3 && len(r.Header.Values("If-Match")) == 1 {
		n, err := strconv.ParseInt(raw[1:len(raw)-1], 10, 64)
		if err == nil && n > 0 && raw == strconv.Quote(strconv.FormatInt(n, 10)) {
			return n, true
		}
	}
	writeError(w, http.StatusBadRequest, "invalid If-Match")
	return 0, false
}

// A conditional write affects zero rows for both missing and stale resources.
func catalogError(w http.ResponseWriter, err error, lookup func() error) {
	if errors.Is(err, service.ErrNotFound) {
		err = lookup()
		if err == nil {
			writeError(w, http.StatusPreconditionFailed, "stale version")
			return
		}
	}
	handleError(w, err)
}
