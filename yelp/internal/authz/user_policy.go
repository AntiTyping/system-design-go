package authz

import "yelp/internal/domain"

type UserPolicy struct {
	subject Subject
}

func NewUserPolicy(subject Subject) *UserPolicy {
	return &UserPolicy{subject: subject}
}

func (p *UserPolicy) CanRead() bool {
	return p.subject.Role == domain.RoleAdmin
}

func (p *UserPolicy) CanCreate() bool {
	return p.subject.Role == domain.RoleAdmin
}

func (p *UserPolicy) CanUpdate() bool {
	return p.subject.Role == domain.RoleAdmin
}

func (p *UserPolicy) CanDelete() bool {
	return p.subject.Role == domain.RoleAdmin
}
