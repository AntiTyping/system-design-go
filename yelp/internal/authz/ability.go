package authz

type Ability struct {
	subject Subject
	rules   []Rule
}

func NewAbility(subject Subject) *Ability {
	return &Ability{subject: subject}
}

func (a *Ability) Can(action Action, resource Resource) {
	a.rules = append(a.rules, Rule{Allow: true, Action: action, Resource: resource})
}

func (a *Ability) CanIf(action Action, resource Resource, cond func(Subject, any) bool) {
	a.rules = append(a.rules, Rule{Allow: true, Action: action, Resource: resource, Condition: cond})
}

func (a *Ability) Cannot(action Action, resource Resource) {
	a.rules = append(a.rules, Rule{Allow: false, Action: action, Resource: resource})
}

func (a *Ability) Allowed(action Action, resource Resource, instance any) bool {
	for i := len(a.rules) - 1; i >= 0; i-- {
		r := a.rules[i]
		if !matchesAction(r.Action, action) || r.Resource != resource {
			continue
		}
		if r.Condition != nil {
			if r.Condition(a.subject, instance) {
				return r.Allow
			}
			continue
		}
		return r.Allow
	}
	return false
}

func matchesAction(ruleAction, requested Action) bool {
	return ruleAction == ActionManage || ruleAction == requested
}

func (a *Ability) AllowedActions(resource Resource) []Action {
	actions := []Action{ActionRead, ActionCreate, ActionUpdate, ActionDelete}
	var result []Action
	for _, act := range actions {
		if a.Allowed(act, resource, nil) {
			result = append(result, act)
		}
	}
	return result
}
