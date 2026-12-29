package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/service"
)

type RoomTypeHandler struct {
	service *service.RoomTypeService
}

func NewRoomTypeHandler(s *service.RoomTypeService) *RoomTypeHandler {
	return &RoomTypeHandler{
		service: s,
	}
}

func validRoomTypeFields(fields map[string]json.RawMessage) bool {
	for key, value := range fields {
		switch key {
		case "hotel_id", "name", "capacity":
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

func (h *RoomTypeHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req model.CreateRoomTypeRequest

	fields, err := readJSON(w, r, &req)
	if err != nil || !validRoomTypeFields(fields) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	roomType, err := h.service.Create(r.Context(), req)
	if err != nil {
		handleError(w, err)
		return
	}

	setVersion(w, roomType.Version)
	writeJSON(w, http.StatusCreated, roomType)
}

func (h *RoomTypeHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}

	roomType, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}

	setVersion(w, roomType.Version)
	writeJSON(w, http.StatusOK, roomType)
}

func (h *RoomTypeHandler) GetAll(
	w http.ResponseWriter,
	r *http.Request,
) {
	roomTypes, err := h.service.GetAll(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, roomTypes)
}

func (h *RoomTypeHandler) Update(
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

	var req model.UpdateRoomTypeRequest

	fields, err := readJSON(w, r, &req)
	if err != nil || !validRoomTypeFields(fields) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	_, req.DescriptionSet = fields["description"]

	roomType, err := h.service.Update(r.Context(), id, version, req)
	if err != nil {
		catalogError(w, err, func() error {
			_, lookupErr := h.service.GetByID(r.Context(), id)
			return lookupErr
		})
		return
	}

	setVersion(w, roomType.Version)
	writeJSON(w, http.StatusOK, roomType)
}

func (h *RoomTypeHandler) Delete(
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
