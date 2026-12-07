package handler

import (
	"net/http"

	"yelp/internal/authz"
	"yelp/internal/middleware"
)

type AbilitiesHandler struct{}

func NewAbilitiesHandler() *AbilitiesHandler {
	return &AbilitiesHandler{}
}

func (h *AbilitiesHandler) GetAbilities(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())

	policies := map[string]authz.Policy{
		"Review":   authz.NewReviewPolicy(subject, nil),
		"Business": authz.NewBusinessPolicy(subject),
		"Category": authz.NewCategoryPolicy(subject),
		"User":     authz.NewUserPolicy(subject),
	}

	result := make(map[string][]string)
	for name, policy := range policies {
		result[name] = authz.AllowedActions(policy)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"abilities": result,
		"role":      string(subject.Role),
	})
}
