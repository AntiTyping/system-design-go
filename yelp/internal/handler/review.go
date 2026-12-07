package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"yelp/internal/authz"
	"yelp/internal/domain"
	"yelp/internal/middleware"
	"yelp/internal/service"
)

type ReviewHandler struct {
	svc *service.ReviewService
}

func NewReviewHandler(svc *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{svc: svc}
}

func (h *ReviewHandler) ListByBusiness(w http.ResponseWriter, r *http.Request) {
	bizID, err := uuid.Parse(chi.URLParam(r, "businessId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid business id")
		return
	}

	page := queryInt(r, "page", 1)
	size := queryInt(r, "size", 20)

	reviews, total, err := h.svc.ListByBusiness(r.Context(), bizID, page, size)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list reviews")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"reviews": reviews,
		"total":   total,
		"page":    page,
		"size":    size,
	})
}

type createReviewRequest struct {
	Rating int    `json:"rating"`
	Body   string `json:"body"`
}

func (h *ReviewHandler) Create(w http.ResponseWriter, r *http.Request) {
	bizID, err := uuid.Parse(chi.URLParam(r, "businessId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid business id")
		return
	}

	subject := middleware.SubjectFromContext(r.Context())
	policy := authz.NewReviewPolicy(subject, nil)
	if !authorize(w, r, policy.CanCreate(), "create review") {
		return
	}

	userID := middleware.UserIDFromContext(r.Context())

	var req createReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Rating < 1 || req.Rating > 5 {
		writeError(w, http.StatusBadRequest, "rating must be between 1 and 5")
		return
	}
	if req.Body == "" {
		writeError(w, http.StatusBadRequest, "review body is required")
		return
	}

	review := &domain.Review{
		BusinessID: bizID,
		UserID:     userID,
		Rating:     req.Rating,
		Body:       req.Body,
	}

	if err := h.svc.Create(r.Context(), review); err != nil {
		writeError(w, http.StatusConflict, "you have already reviewed this business")
		return
	}

	writeJSON(w, http.StatusCreated, review)
}

func (h *ReviewHandler) Update(w http.ResponseWriter, r *http.Request) {
	reviewID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid review id")
		return
	}

	existing, err := h.svc.GetByID(r.Context(), reviewID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch review")
		return
	}
	if existing == nil {
		writeError(w, http.StatusNotFound, "review not found")
		return
	}

	subject := middleware.SubjectFromContext(r.Context())
	policy := authz.NewReviewPolicy(subject, existing)
	if !authorize(w, r, policy.CanUpdate(), "update review") {
		return
	}

	var req createReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Rating < 1 || req.Rating > 5 {
		writeError(w, http.StatusBadRequest, "rating must be between 1 and 5")
		return
	}

	existing.Rating = req.Rating
	existing.Body = req.Body

	if err := h.svc.Update(r.Context(), existing); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update review")
		return
	}

	writeJSON(w, http.StatusOK, existing)
}

func (h *ReviewHandler) Delete(w http.ResponseWriter, r *http.Request) {
	reviewID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid review id")
		return
	}

	existing, err := h.svc.GetByID(r.Context(), reviewID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch review")
		return
	}
	if existing == nil {
		writeError(w, http.StatusNotFound, "review not found")
		return
	}

	subject := middleware.SubjectFromContext(r.Context())
	policy := authz.NewReviewPolicy(subject, existing)
	if !authorize(w, r, policy.CanDelete(), "delete review") {
		return
	}

	if err := h.svc.Delete(r.Context(), reviewID, existing.BusinessID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete review")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
