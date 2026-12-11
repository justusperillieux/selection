package selection

import "slices"

const (
	reasonMatched      = "matched"
	reasonNotMatched   = "not_matched"
	reasonMissingFact  = "missing_fact"
	reasonKindMismatch = "kind_mismatch"
)

// Decision is the result of Admit.
type Decision struct {
	// Allowed reports whether every requirement matched.
	Allowed bool
	// Reasons holds one Reason per requirement, in requirement order.
	Reasons []Reason
}

// Evaluate validates facts and requirement and explains whether the
// requirement matches. A missing fact or a fact whose kind no value can be
// compared with is a negative Reason, not an error. Errors match
// ErrInvalidFacts or ErrInvalidRequirement.
func Evaluate(facts Facts, requirement Requirement) (Reason, error) {
	if err := facts.Validate(); err != nil {
		return Reason{}, err
	}
	if err := requirement.Validate(); err != nil {
		return Reason{}, err
	}
	return evaluateRequirement(facts, requirement), nil
}

// Admit evaluates every requirement against facts without stopping at the
// first failure and allows the facts only if all requirements match. An empty
// requirement list allows valid facts. Errors match ErrInvalidFacts or
// ErrInvalidRequirement; no partial Decision is returned.
func Admit(facts Facts, requirements []Requirement) (Decision, error) {
	if err := facts.Validate(); err != nil {
		return Decision{}, err
	}

	decision := Decision{
		Allowed: true,
		Reasons: make([]Reason, 0, len(requirements)),
	}
	for _, requirement := range requirements {
		if err := requirement.Validate(); err != nil {
			return Decision{}, err
		}
		reason := evaluateRequirement(facts, requirement)
		decision.Reasons = append(decision.Reasons, reason)
		if !reason.Matched {
			decision.Allowed = false
		}
	}
	return decision, nil
}

func evaluateRequirement(facts Facts, requirement Requirement) Reason {
	reason := Reason{Key: requirement.Key, Operator: requirement.Operator}
	fact, ok := facts[requirement.Key]
	if !ok {
		reason.Code = reasonMissingFact
		return reason
	}

	switch requirement.Operator {
	case Exists:
		return finishReason(reason, true)
	case Equal, NotEqual:
		matched, compatible := equalValues(fact, requirement.Values[0])
		if !compatible {
			reason.Code = reasonKindMismatch
			return reason
		}
		if requirement.Operator == NotEqual {
			matched = !matched
		}
		return finishReason(reason, matched)
	case In, NotIn:
		compatible := false
		matched := false
		for _, expected := range requirement.Values {
			equal, sameKind := equalValues(fact, expected)
			if !sameKind {
				continue
			}
			compatible = true
			matched = matched || equal
		}
		if !compatible {
			reason.Code = reasonKindMismatch
			return reason
		}
		if requirement.Operator == NotIn {
			matched = !matched
		}
		return finishReason(reason, matched)
	case GreaterOrEqual, LessOrEqual:
		actual, ok := fact.AsNumber()
		if !ok {
			reason.Code = reasonKindMismatch
			return reason
		}
		expected, _ := requirement.Values[0].AsNumber()
		if requirement.Operator == GreaterOrEqual {
			return finishReason(reason, actual >= expected)
		}
		return finishReason(reason, actual <= expected)
	case Contains:
		values, ok := fact.AsStrings()
		if !ok {
			reason.Code = reasonKindMismatch
			return reason
		}
		needle, _ := requirement.Values[0].AsString()
		return finishReason(reason, slices.Contains(values, needle))
	default:
		panic("validated requirement has unknown operator")
	}
}

func finishReason(reason Reason, matched bool) Reason {
	reason.Matched = matched
	if matched {
		reason.Code = reasonMatched
	} else {
		reason.Code = reasonNotMatched
	}
	return reason
}

func equalValues(left, right Value) (bool, bool) {
	if left.Kind() != right.Kind() {
		return false, false
	}

	switch left.Kind() {
	case KindString:
		return left.text == right.text, true
	case KindNumber:
		return left.number == right.number, true
	case KindBoolean:
		return left.boolean == right.boolean, true
	case KindStrings:
		return slices.Equal(left.strings, right.strings), true
	default:
		return false, false
	}
}
