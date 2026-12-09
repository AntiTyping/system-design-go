package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"bitly/internal/middleware"
	"bitly/internal/service"
)

type URLHandler struct {
	urlSvc   *service.URLService
	clickSvc *service.ClickService
}

func NewURLHandler(urlSvc *service.URLService, clickSvc *service.ClickService) *URLHandler {
	return &URLHandler{urlSvc: urlSvc, clickSvc: clickSvc}
}

type createURLRequest struct {
	URL         string     `json:"url"`
	CustomAlias string     `json:"custom_alias,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

func (h *URLHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}

	if req.CustomAlias != "" {
		if len(req.CustomAlias) < 3 || len(req.CustomAlias) > 10 {
			writeError(w, http.StatusBadRequest, "custom alias must be 3-10 characters")
			return
		}
		for _, c := range req.CustomAlias {
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
				writeError(w, http.StatusBadRequest, "custom alias must be alphanumeric")
				return
			}
		}
	}

	userID := middleware.UserIDFromContext(r.Context())
	u, err := h.urlSvc.Create(r.Context(), req.URL, &userID, req.ExpiresAt, req.CustomAlias)
	if err != nil {
		if err.Error() == "alias already taken" {
			writeError(w, http.StatusConflict, "custom alias is already taken")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create short URL")
		return
	}

	writeJSON(w, http.StatusCreated, u)
}

func (h *URLHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	page := queryInt(r, "page", 1)
	size := queryInt(r, "size", 20)

	urls, total, err := h.urlSvc.ListByUser(r.Context(), userID, page, size)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list URLs")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"urls":  urls,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

func (h *URLHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid URL ID")
		return
	}

	userID := middleware.UserIDFromContext(r.Context())
	u, err := h.urlSvc.GetByID(r.Context(), id, userID)
	if err != nil {
		if err.Error() == "not found" {
			writeError(w, http.StatusNotFound, "URL not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get URL")
		return
	}
	if u == nil {
		writeError(w, http.StatusNotFound, "URL not found")
		return
	}

	writeJSON(w, http.StatusOK, u)
}

func (h *URLHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid URL ID")
		return
	}

	userID := middleware.UserIDFromContext(r.Context())
	if err := h.urlSvc.Delete(r.Context(), id, userID); err != nil {
		if err.Error() == "not found" {
			writeError(w, http.StatusNotFound, "URL not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete URL")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *URLHandler) Stats(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid URL ID")
		return
	}

	userID := middleware.UserIDFromContext(r.Context())
	u, err := h.urlSvc.GetByID(r.Context(), id, userID)
	if err != nil {
		if err.Error() == "not found" {
			writeError(w, http.StatusNotFound, "URL not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get URL")
		return
	}
	if u == nil {
		writeError(w, http.StatusNotFound, "URL not found")
		return
	}

	page := queryInt(r, "page", 1)
	size := queryInt(r, "size", 50)

	clicks, totalClicks, err := h.clickSvc.ListByURL(r.Context(), id, page, size)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get click stats")
		return
	}

	realtimeCount, _ := h.urlSvc.GetClickCount(r.Context(), u.ShortCode)

	writeJSON(w, http.StatusOK, map[string]any{
		"url":            u,
		"realtime_clicks": realtimeCount,
		"total_clicks":   totalClicks,
		"clicks":         clicks,
		"page":           page,
		"size":           size,
	})
}
