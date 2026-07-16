package selection

import "fmt"

type Operator string

const (
	Exists         Operator = "exists"
	Equal          Operator = "equal"
	NotEqual       Operator = "not_equal"
	In             Operator = "in"
	NotIn          Operator = "not_in"
	GreaterOrEqual Operator = "greater_or_equal"
	LessOrEqual    Operator = "less_or_equal"
	Contains       Operator = "contains"
)

type Requirement struct {
	Key      string
	Operator Operator
	Values   []Value
}

type Reason struct {
	Key      string
	Operator Operator
	Matched  bool
	Code     string
}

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
