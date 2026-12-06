package authz

import "fmt"

type AccessDeniedError struct {
	Action   Action
	Resource Resource
}

func (e *AccessDeniedError) Error() string {
	return fmt.Sprintf("access denied: cannot %s %s", e.Action, e.Resource)
}

func Authorize(ability *Ability, action Action, resource Resource, instance any) error {
	if !ability.Allowed(action, resource, instance) {
		return &AccessDeniedError{Action: action, Resource: resource}
	}
	return nil
}
