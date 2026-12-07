package handler

import (
	"net/http"
)

func authorize(w http.ResponseWriter, r *http.Request, allowed bool, action string) bool {
	if !allowed {
		writeError(w, http.StatusForbidden, "access denied: cannot "+action)
		return false
	}
	return true
}
