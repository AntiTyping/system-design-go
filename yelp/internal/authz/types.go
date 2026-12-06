package authz

import (
	"github.com/google/uuid"
	"yelp/internal/domain"
)

type Action string

const (
	ActionRead   Action = "read"
	ActionCreate Action = "create"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
	ActionManage Action = "manage"
)

type Resource string

const (
	ResourceReview   Resource = "Review"
	ResourceBusiness Resource = "Business"
	ResourceCategory Resource = "Category"
	ResourceUser     Resource = "User"
)

type Subject struct {
	ID   uuid.UUID
	Role domain.Role
}

type Rule struct {
	Allow     bool
	Action    Action
	Resource  Resource
	Condition func(subject Subject, resource any) bool
}
