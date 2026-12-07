package authz

import "yelp/internal/domain"

type CategoryPolicy struct {
	subject Subject
}

func NewCategoryPolicy(subject Subject) *CategoryPolicy {
	return &CategoryPolicy{subject: subject}
}

func (p *CategoryPolicy) CanRead() bool {
	return true
}

func (p *CategoryPolicy) CanCreate() bool {
	return p.subject.Role == domain.RoleAdmin
}

func (p *CategoryPolicy) CanUpdate() bool {
	return p.subject.Role == domain.RoleAdmin
}

func (p *CategoryPolicy) CanDelete() bool {
	return p.subject.Role == domain.RoleAdmin
}
