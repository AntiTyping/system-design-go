package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"bitly/internal/service"
)

type RedirectHandler struct {
	svc *service.URLService
}

func NewRedirectHandler(svc *service.URLService) *RedirectHandler {
	return &RedirectHandler{svc: svc}
}

func (h *RedirectHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")
	if shortCode == "" {
		writeError(w, http.StatusBadRequest, "missing short code")
		return
	}

	u, err := h.svc.Resolve(r.Context(), shortCode)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to resolve URL")
		return
	}
	if u == nil {
		writeError(w, http.StatusNotFound, "short URL not found")
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Header().Set("Location", u.OriginalURL)
	w.WriteHeader(http.StatusMovedPermanently)

	if u.ID.String() != "00000000-0000-0000-0000-000000000000" {
		h.svc.RecordClick(u, r)
	}
}
