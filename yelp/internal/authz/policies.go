package authz

import "yelp/internal/domain"

func DefineAbilities(subject Subject) *Ability {
	a := NewAbility(subject)

	a.Can(ActionRead, ResourceBusiness)
	a.Can(ActionRead, ResourceCategory)
	a.Can(ActionRead, ResourceReview)

	if subject.Role == domain.RoleGuest {
		return a
	}

	a.Can(ActionCreate, ResourceReview)

	a.CanIf(ActionUpdate, ResourceReview, func(s Subject, res any) bool {
		if r, ok := res.(*domain.Review); ok {
			return r.UserID == s.ID
		}
		return false
	})
	a.CanIf(ActionDelete, ResourceReview, func(s Subject, res any) bool {
		if r, ok := res.(*domain.Review); ok {
			return r.UserID == s.ID
		}
		return false
	})

	if subject.Role == domain.RoleUser {
		return a
	}

	a.Can(ActionUpdate, ResourceReview)
	a.Can(ActionDelete, ResourceReview)

	if subject.Role == domain.RoleModerator {
		return a
	}

	a.Can(ActionManage, ResourceBusiness)
	a.Can(ActionManage, ResourceReview)
	a.Can(ActionManage, ResourceCategory)
	a.Can(ActionManage, ResourceUser)

	return a
}
