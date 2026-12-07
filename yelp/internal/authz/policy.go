package authz

import (
	"github.com/google/uuid"
	"yelp/internal/domain"
)

type Subject struct {
	ID   uuid.UUID
	Role domain.Role
}

type Policy interface {
	CanRead() bool
	CanCreate() bool
	CanUpdate() bool
	CanDelete() bool
}

func AllowedActions(p Policy) []string {
	var actions []string
	if p.CanRead() {
		actions = append(actions, "read")
	}
	if p.CanCreate() {
		actions = append(actions, "create")
	}
	if p.CanUpdate() {
		actions = append(actions, "update")
	}
	if p.CanDelete() {
		actions = append(actions, "delete")
	}
	return actions
}
