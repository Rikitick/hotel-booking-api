package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/service"
)

type HotelHandler struct {
	service *service.HotelService
}

func NewHotelHandler(s *service.HotelService) *HotelHandler {
	return &HotelHandler{
		service: s,
	}
}

func validHotelFields(fields map[string]json.RawMessage) bool {
	for key, value := range fields {
		switch key {
		case "name", "city", "address", "rating":
			if string(value) == "null" {
				return false
			}

		case "description":
			continue

		default:
			return false
		}
	}

	return true
}

func (h *HotelHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req model.CreateHotelRequest

	fields, err := readJSON(w, r, &req)
	if err != nil || !validHotelFields(fields) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	hotel, err := h.service.Create(r.Context(), req)
	if err != nil {
		handleError(w, err)
		return
	}

	setVersion(w, hotel.Version)
	writeJSON(w, http.StatusCreated, hotel)
}

func (h *HotelHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}

	hotel, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}

	setVersion(w, hotel.Version)
	writeJSON(w, http.StatusOK, hotel)
}

func (h *HotelHandler) GetAll(
	w http.ResponseWriter,
	r *http.Request,
) {
	hotels, err := h.service.GetAll(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, hotels)
}

func (h *HotelHandler) Update(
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

	var req model.UpdateHotelRequest

	fields, err := readJSON(w, r, &req)
	if err != nil || !validHotelFields(fields) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	_, req.DescriptionSet = fields["description"]

	hotel, err := h.service.Update(r.Context(), id, version, req)
	if err != nil {
		catalogError(w, err, func() error {
			_, lookupErr := h.service.GetByID(r.Context(), id)
			return lookupErr
		})
		return
	}

	setVersion(w, hotel.Version)
	writeJSON(w, http.StatusOK, hotel)
}

func (h *HotelHandler) Delete(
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
