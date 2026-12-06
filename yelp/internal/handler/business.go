package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"yelp/internal/service"
)

type BusinessHandler struct {
	svc *service.BusinessService
}

func NewBusinessHandler(svc *service.BusinessService) *BusinessHandler {
	return &BusinessHandler{svc: svc}
}

func (h *BusinessHandler) List(w http.ResponseWriter, r *http.Request) {
	page := queryInt(r, "page", 1)
	size := queryInt(r, "size", 20)

	businesses, err := h.svc.List(r.Context(), page, size)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list businesses")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"businesses": businesses,
		"page":       page,
		"size":       size,
	})
}

func (h *BusinessHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid business id")
		return
	}

	business, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "business not found")
		return
	}

	writeJSON(w, http.StatusOK, business)
}
