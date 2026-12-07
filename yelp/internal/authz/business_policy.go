package authz

import "yelp/internal/domain"

type BusinessPolicy struct {
	subject Subject
}

func NewBusinessPolicy(subject Subject) *BusinessPolicy {
	return &BusinessPolicy{subject: subject}
}

func (p *BusinessPolicy) CanRead() bool {
	return true
}

func (p *BusinessPolicy) CanCreate() bool {
	return p.subject.Role == domain.RoleAdmin
}

func (p *BusinessPolicy) CanUpdate() bool {
	return p.subject.Role == domain.RoleAdmin
}

func (p *BusinessPolicy) CanDelete() bool {
	return p.subject.Role == domain.RoleAdmin
}
