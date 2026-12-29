package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/service"
)

type RoomHandler struct {
	service *service.RoomService
}

func NewRoomHandler(s *service.RoomService) *RoomHandler {
	return &RoomHandler{
		service: s,
	}
}

func validRoomFields(fields map[string]json.RawMessage) bool {
	for key, value := range fields {
		switch key {
		case "room_type_id", "number":
			if string(value) == "null" {
				return false
			}

		default:
			return false
		}
	}

	return true
}

func (h *RoomHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req model.CreateRoomRequest

	fields, err := readJSON(w, r, &req)
	if err != nil || !validRoomFields(fields) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	room, err := h.service.Create(r.Context(), req)
	if err != nil {
		handleError(w, err)
		return
	}

	setVersion(w, room.Version)
	writeJSON(w, http.StatusCreated, room)
}

func (h *RoomHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}

	room, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}

	setVersion(w, room.Version)
	writeJSON(w, http.StatusOK, room)
}

func (h *RoomHandler) GetAll(
	w http.ResponseWriter,
	r *http.Request,
) {
	rooms, err := h.service.GetAll(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, rooms)
}

func (h *RoomHandler) Update(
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

	var req model.UpdateRoomRequest

	fields, err := readJSON(w, r, &req)
	if err != nil || !validRoomFields(fields) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	room, err := h.service.Update(r.Context(), id, version, req)
	if err != nil {
		catalogError(w, err, func() error {
			_, lookupErr := h.service.GetByID(r.Context(), id)
			return lookupErr
		})
		return
	}

	setVersion(w, room.Version)
	writeJSON(w, http.StatusOK, room)
}

func (h *RoomHandler) Delete(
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
