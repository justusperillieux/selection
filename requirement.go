package selection

import "fmt"

// Operator selects how a Requirement compares a fact with its values. The
// string values are stable.
type Operator string

// Operators. Values are compared only with a fact of the same kind; a fact
// whose kind no value shares does not match and is reported as
// "kind_mismatch".
const (
	// Exists matches when the fact is present. It takes no values.
	Exists Operator = "exists"
	// Equal matches a fact equal to its single value of the same kind.
	Equal Operator = "equal"
	// NotEqual matches a fact that differs from its single value of the same
	// kind.
	NotEqual Operator = "not_equal"
	// In matches a fact equal to any of its values of the same kind. It takes
	// at least one value.
	In Operator = "in"
	// NotIn matches a fact equal to none of its values of the same kind. It
	// takes at least one value.
	NotIn Operator = "not_in"
	// GreaterOrEqual matches a number fact greater than or equal to its single
	// number value.
	GreaterOrEqual Operator = "greater_or_equal"
	// LessOrEqual matches a number fact less than or equal to its single
	// number value.
	LessOrEqual Operator = "less_or_equal"
	// Contains matches a string-list fact that contains its single string
	// value.
	Contains Operator = "contains"
)

// Requirement tests the fact named Key with Operator against Values.
type Requirement struct {
	Key      string
	Operator Operator
	Values   []Value
}

// Reason explains the result of evaluating one Requirement.
type Reason struct {
	Key      string
	Operator Operator
	// Matched reports whether the requirement matched.
	Matched bool
	// Code is "matched" or "not_matched" when the fact was compared,
	// "missing_fact" when Key is absent, and "kind_mismatch" when no value has
	// the kind the operator needs for the fact.
	Code string
}

// Validate reports an error matching ErrInvalidRequirement if Key is empty, the
// operator is unknown, the number of values does not suit the operator, a
// value is invalid (also matching ErrInvalidValue), GreaterOrEqual or
// LessOrEqual has a non-number value, or Contains has a non-string value.
func (requirement Requirement) Validate() error {
	if requirement.Key == "" {
		return fmt.Errorf("%w: key is empty", ErrInvalidRequirement)
	}

	switch requirement.Operator {
	case Exists:
		if len(requirement.Values) != 0 {
			return fmt.Errorf("%w: operator %q requires no values", ErrInvalidRequirement, requirement.Operator)
		}
	case Equal, NotEqual, GreaterOrEqual, LessOrEqual, Contains:
		if len(requirement.Values) != 1 {
			return fmt.Errorf("%w: operator %q requires exactly one value", ErrInvalidRequirement, requirement.Operator)
		}
	case In, NotIn:
		if len(requirement.Values) == 0 {
			return fmt.Errorf("%w: operator %q requires at least one value", ErrInvalidRequirement, requirement.Operator)
		}
	default:
		return fmt.Errorf("%w: unknown operator %q", ErrInvalidRequirement, requirement.Operator)
	}

	for index, value := range requirement.Values {
		if err := value.Validate(); err != nil {
			return fmt.Errorf("%w: value %d: %w", ErrInvalidRequirement, index, err)
		}
	}

	switch requirement.Operator {
	case GreaterOrEqual, LessOrEqual:
		if requirement.Values[0].Kind() != KindNumber {
			return fmt.Errorf("%w: operator %q requires a number", ErrInvalidRequirement, requirement.Operator)
		}
	case Contains:
		if requirement.Values[0].Kind() != KindString {
			return fmt.Errorf("%w: operator %q requires a string", ErrInvalidRequirement, requirement.Operator)
		}
	}

	return nil
}
