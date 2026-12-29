package handler

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/Rikitick/hotel-booking-api/internal/service"
)

func (h *HotelHandler) Card(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}
	card, err := h.service.Card(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, card)
}

func (h *HotelHandler) Availability(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		handleError(w, service.ErrInvalidInput)
		return
	}
	var typeID int64
	for key, values := range q {
		if len(values) != 1 || values[0] == "" {
			handleError(w, service.ErrInvalidInput)
			return
		}
		switch key {
		case "date", "check_in", "check_out":
		case "room_type_id":
			typeID, err = strconv.ParseInt(values[0], 10, 64)
			if err != nil || typeID <= 0 {
				handleError(w, service.ErrInvalidInput)
				return
			}
		default:
			handleError(w, service.ErrInvalidInput)
			return
		}
	}
	data, err := h.service.Availability(r.Context(), id, typeID, q.Get("date"), q.Get("check_in"), q.Get("check_out"))
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}
