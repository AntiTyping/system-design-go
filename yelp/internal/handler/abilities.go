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
	ability := authz.DefineAbilities(subject)

	resources := []authz.Resource{
		authz.ResourceReview,
		authz.ResourceBusiness,
		authz.ResourceCategory,
		authz.ResourceUser,
	}

	result := make(map[string][]string)
	for _, res := range resources {
		actions := ability.AllowedActions(res)
		strs := make([]string, len(actions))
		for i, a := range actions {
			strs[i] = string(a)
		}
		result[string(res)] = strs
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"abilities": result,
		"role":      string(subject.Role),
	})
}
