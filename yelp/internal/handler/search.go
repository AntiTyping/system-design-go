package handler

import (
	"net/http"

	"yelp/internal/domain"
	"yelp/internal/service"
)

type SearchHandler struct {
	svc *service.SearchService
}

func NewSearchHandler(svc *service.SearchService) *SearchHandler {
	return &SearchHandler{svc: svc}
}

func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	params := &domain.SearchParams{
		Query:     r.URL.Query().Get("q"),
		Lat:       queryFloat(r, "lat"),
		Lng:       queryFloat(r, "lng"),
		Radius:    r.URL.Query().Get("radius"),
		Category:  r.URL.Query().Get("category"),
		MinRating: queryFloat(r, "min_rating"),
		PriceLow:  queryIntPtr(r, "price_low"),
		PriceHigh: queryIntPtr(r, "price_high"),
		Page:      queryInt(r, "page", 1),
		Size:      queryInt(r, "size", 20),
	}

	result, err := h.svc.Search(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *SearchHandler) Suggest(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		writeJSON(w, http.StatusOK, &domain.SuggestResult{})
		return
	}

	result, err := h.svc.Suggest(r.Context(), q)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "suggest failed")
		return
	}

	writeJSON(w, http.StatusOK, result)
}
