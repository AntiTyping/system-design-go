package middleware

import (
	"context"

	"github.com/google/uuid"

	"yelp/internal/authz"
	"yelp/internal/domain"
)

func SubjectFromContext(ctx context.Context) authz.Subject {
	uid := UserIDFromContext(ctx)
	if uid == uuid.Nil {
		return authz.Subject{Role: domain.RoleGuest}
	}
	return authz.Subject{
		ID:   uid,
		Role: UserRoleFromContext(ctx),
	}
}
