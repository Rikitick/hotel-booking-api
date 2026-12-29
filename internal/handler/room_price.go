package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/service"
)

type RoomPriceHandler struct {
	service *service.RoomPriceService
}

func NewRoomPriceHandler(s *service.RoomPriceService) *RoomPriceHandler {
	return &RoomPriceHandler{
		service: s,
	}
}

func validRoomPriceFields(fields map[string]json.RawMessage) bool {
	for key, value := range fields {
		switch key {
		case "room_type_id", "date", "price":
			if string(value) == "null" {
				return false
			}

		default:
			return false
		}
	}

	return true
}

func (h *RoomPriceHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req model.CreateRoomPriceRequest

	fields, err := readJSON(w, r, &req)
	if err != nil || !validRoomPriceFields(fields) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	roomPrice, err := h.service.Create(r.Context(), req)
	if err != nil {
		handleError(w, err)
		return
	}

	setVersion(w, roomPrice.Version)
	writeJSON(w, http.StatusCreated, roomPrice)
}

func (h *RoomPriceHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}

	roomPrice, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}

	setVersion(w, roomPrice.Version)
	writeJSON(w, http.StatusOK, roomPrice)
}

func (h *RoomPriceHandler) GetAll(
	w http.ResponseWriter,
	r *http.Request,
) {
	roomPrices, err := h.service.GetAll(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, roomPrices)
}

func (h *RoomPriceHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}
	version, ok := expectedVersion(w, r)
	if !ok {
		return
	}

	var req model.UpdateRoomPriceRequest

	fields, err := readJSON(w, r, &req)
	if err != nil || !validRoomPriceFields(fields) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	roomPrice, err := h.service.Update(r.Context(), id, version, req)
	if err != nil {
		catalogError(w, err, func() error {
			_, lookupErr := h.service.GetByID(r.Context(), id)
			return lookupErr
		})
		return
	}

	setVersion(w, roomPrice.Version)
	writeJSON(w, http.StatusOK, roomPrice)
}

func (h *RoomPriceHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}
	version, ok := expectedVersion(w, r)
	if !ok {
		return
	}

	if err := h.service.Delete(r.Context(), id, version); err != nil {
		catalogError(w, err, func() error {
			_, lookupErr := h.service.GetByID(r.Context(), id)
			return lookupErr
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
