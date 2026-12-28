package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/Rikitick/hotel-booking-api/internal/service"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("encode json: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, service.ErrNotFound):
		writeError(w, http.StatusNotFound, "resource not found")

	default:
		log.Printf("internal error: %v", err)
		writeError(
			w,
			http.StatusInternalServerError,
			"internal server error",
		)
	}
}

func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		return 0, service.ErrInvalidInput
	}

	return id, nil
}

func readJSON(
	w http.ResponseWriter,
	r *http.Request,
	dst any,
) (map[string]json.RawMessage, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	data, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}

	var fields map[string]json.RawMessage

	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}

	if fields == nil {
		return nil, service.ErrInvalidInput
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return nil, err
	}

	return fields, nil
}
