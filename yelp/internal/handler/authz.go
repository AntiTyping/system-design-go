package handler

import (
	"errors"
	"net/http"

	"yelp/internal/authz"
	"yelp/internal/middleware"
)

func authorize(w http.ResponseWriter, r *http.Request, action authz.Action, resource authz.Resource, instance any) bool {
	subject := middleware.SubjectFromContext(r.Context())
	ability := authz.DefineAbilities(subject)
	if err := authz.Authorize(ability, action, resource, instance); err != nil {
		var denied *authz.AccessDeniedError
		if errors.As(err, &denied) {
			writeError(w, http.StatusForbidden, denied.Error())
		} else {
			writeError(w, http.StatusForbidden, "access denied")
		}
		return false
	}
	return true
}
