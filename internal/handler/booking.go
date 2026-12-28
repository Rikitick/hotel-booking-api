package handler

import (
	"net/http"
	"strconv"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/service"
)

type BookingHandler struct {
	service *service.BookingService
}

func NewBookingHandler(s *service.BookingService) *BookingHandler {
	return &BookingHandler{service: s}
}

func bookingBody(w http.ResponseWriter, r *http.Request, dst any, keys ...string) bool {
	fields, err := readJSON(w, r, dst)
	if err != nil || len(fields) == 0 {
		return false
	}
	for _, k := range keys {
		if string(fields[k]) == "null" {
			return false
		}
		delete(fields, k)
	}
	return len(fields) == 0
}

func bookingResponse(w http.ResponseWriter, code int, data any, err error) {
	if err != nil {
		handleError(w, err)
	} else if code == http.StatusNoContent {
		w.WriteHeader(code)
	} else {
		writeJSON(w, code, data)
	}
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in model.CreateBooking
	if !bookingBody(w, r, &in, "user_id", "hotel_id", "check_in", "check_out", "room_ids") {
		handleError(w, service.ErrInvalidInput)
		return
	}
	b, err := h.service.Create(r.Context(), in)
	bookingResponse(w, http.StatusCreated, b, err)
}

func (h *BookingHandler) List(w http.ResponseWriter, r *http.Request) {
	var userID int64
	if r.URL.Query().Has("user_id") {
		var err error
		userID, err = strconv.ParseInt(r.URL.Query().Get("user_id"), 10, 64)
		if err != nil || userID <= 0 {
			handleError(w, service.ErrInvalidInput)
			return
		}
	}
	items, err := h.service.List(r.Context(), userID)
	bookingResponse(w, http.StatusOK, items, err)
}

func (h *BookingHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}
	b, err := h.service.Get(r.Context(), id)
	bookingResponse(w, http.StatusOK, b, err)
}

func (h *BookingHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	var in model.UpdateBooking
	if err != nil || !bookingBody(w, r, &in, "check_in", "check_out", "status") {
		handleError(w, service.ErrInvalidInput)
		return
	}
	b, err := h.service.Update(r.Context(), id, in)
	bookingResponse(w, http.StatusOK, b, err)
}

func (h *BookingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err == nil {
		err = h.service.Delete(r.Context(), id)
	}
	bookingResponse(w, http.StatusNoContent, nil, err)
}

func (h *BookingHandler) Rooms(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}
	var oldID int64
	if raw := r.PathValue("room_id"); raw != "" {
		oldID, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || oldID <= 0 {
			handleError(w, service.ErrInvalidInput)
			return
		}
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		b, err := h.service.Get(r.Context(), id)
		if err != nil {
			handleError(w, err)
			return
		}
		if oldID == 0 {
			writeJSON(w, http.StatusOK, b.Rooms)
			return
		}
		room, err := service.FindBookingRoom(b, oldID)
		bookingResponse(w, http.StatusOK, room, err)
	case http.MethodDelete:
		_, err := h.service.ChangeRoom(r.Context(), id, oldID, 0)
		bookingResponse(w, http.StatusNoContent, nil, err)
	case http.MethodPost, http.MethodPatch:
		var in model.BookingRoomInput
		if !bookingBody(w, r, &in, "room_id") || in.RoomID <= 0 {
			handleError(w, service.ErrInvalidInput)
			return
		}
		status := http.StatusOK
		if r.Method == http.MethodPost {
			status = http.StatusCreated
		}
		room, err := h.service.ChangeRoom(r.Context(), id, oldID, in.RoomID)
		bookingResponse(w, status, room, err)
	}
}
