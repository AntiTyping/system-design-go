package authz

import "yelp/internal/domain"

type ReviewPolicy struct {
	subject Subject
	review  *domain.Review
}

func NewReviewPolicy(subject Subject, review *domain.Review) *ReviewPolicy {
	return &ReviewPolicy{subject: subject, review: review}
}

func (p *ReviewPolicy) CanRead() bool {
	return true
}

func (p *ReviewPolicy) CanCreate() bool {
	return p.subject.Role != domain.RoleGuest
}

func (p *ReviewPolicy) CanUpdate() bool {
	if p.subject.Role == domain.RoleAdmin || p.subject.Role == domain.RoleModerator {
		return true
	}
	if p.review == nil || p.subject.Role == domain.RoleGuest {
		return false
	}
	return p.review.UserID == p.subject.ID
}

func (p *ReviewPolicy) CanDelete() bool {
	if p.subject.Role == domain.RoleAdmin || p.subject.Role == domain.RoleModerator {
		return true
	}
	if p.review == nil || p.subject.Role == domain.RoleGuest {
		return false
	}
	return p.review.UserID == p.subject.ID
}
