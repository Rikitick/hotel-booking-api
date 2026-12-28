package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/service"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(s *service.UserService) *UserHandler {
	return &UserHandler{
		service: s,
	}
}

func validUserFields(fields map[string]json.RawMessage) bool {
	for key, value := range fields {
		switch key {
		case "first_name", "last_name", "email", "password":
			if string(value) == "null" {
				return false
			}

		default:
			return false
		}
	}

	return true
}

func (h *UserHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req model.UserInput

	fields, err := readJSON(w, r, &req)
	if err != nil || !validUserFields(fields) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.service.Create(r.Context(), req)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *UserHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}

	user, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *UserHandler) GetAll(
	w http.ResponseWriter,
	r *http.Request,
) {
	users, err := h.service.GetAll(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func (h *UserHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}

	var req model.UserInput

	fields, err := readJSON(w, r, &req)
	if err != nil || !validUserFields(fields) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *UserHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseID(r)
	if err != nil {
		handleError(w, err)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
