package selection

import (
	"fmt"
	"math"
	"slices"
)

// Kind identifies the type of a Value. The zero Kind is invalid.
type Kind uint8

// Value kinds. Their numeric values are stable.
const (
	// KindString is a single string.
	KindString Kind = iota + 1
	// KindNumber is a finite float64.
	KindNumber
	// KindBoolean is a boolean.
	KindBoolean
	// KindStrings is an ordered list of strings.
	KindStrings
)

// Value is an immutable tagged fact or operand value. Construct values with
// String, Number, Boolean or Strings and read them with the matching
// accessor. The zero Value is invalid.
type Value struct {
	kind    Kind
	text    string
	number  float64
	boolean bool
	strings []string
}

// String returns a KindString value.
func String(value string) Value {
	return Value{kind: KindString, text: value}
}

// Number returns a KindNumber value. NaN and infinities are accepted here but
// rejected by Validate.
func Number(value float64) Value {
	return Value{kind: KindNumber, number: value}
}

// Boolean returns a KindBoolean value.
func Boolean(value bool) Value {
	return Value{kind: KindBoolean, boolean: value}
}

// Strings returns a KindStrings value holding a copy of values, in order.
func Strings(values ...string) Value {
	return Value{kind: KindStrings, strings: slices.Clone(values)}
}

// Kind returns the kind of value; it is zero for the zero Value.
func (value Value) Kind() Kind {
	return value.kind
}

// AsString returns the string and true if value is a KindString value.
func (value Value) AsString() (string, bool) {
	if value.kind != KindString {
		return "", false
	}
	return value.text, true
}

// AsNumber returns the number and true if value is a KindNumber value.
func (value Value) AsNumber() (float64, bool) {
	if value.kind != KindNumber {
		return 0, false
	}
	return value.number, true
}

// AsBoolean returns the boolean and true if value is a KindBoolean value.
func (value Value) AsBoolean() (bool, bool) {
	if value.kind != KindBoolean {
		return false, false
	}
	return value.boolean, true
}

// AsStrings returns a copy of the list and true if value is a KindStrings
// value.
func (value Value) AsStrings() ([]string, bool) {
	if value.kind != KindStrings {
		return nil, false
	}
	return slices.Clone(value.strings), true
}

// Validate reports an error matching ErrInvalidValue if value has an unknown
// kind or holds a NaN or infinite number.
func (value Value) Validate() error {
	switch value.kind {
	case KindString, KindBoolean, KindStrings:
		return nil
	case KindNumber:
		if math.IsNaN(value.number) || math.IsInf(value.number, 0) {
			return fmt.Errorf("%w: number must be finite", ErrInvalidValue)
		}
		return nil
	default:
		return fmt.Errorf("%w: unknown kind %d", ErrInvalidValue, value.kind)
	}
}

// Facts maps fact keys to values. Keys must be non-empty; nil and empty Facts
// are valid.
type Facts map[string]Value

// Clone returns a copy of facts that shares no storage with it, including the
// storage of string lists. Clone of nil Facts is nil.
func (facts Facts) Clone() Facts {
	if facts == nil {
		return nil
	}

	clone := make(Facts, len(facts))
	for key, value := range facts {
		value.strings = slices.Clone(value.strings)
		clone[key] = value
	}
	return clone
}

// Validate checks keys in sorted order and reports the first empty key or
// invalid value with an error matching ErrInvalidFacts. An invalid value also
// matches ErrInvalidValue.
func (facts Facts) Validate() error {
	keys := make([]string, 0, len(facts))
	for key := range facts {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	for _, key := range keys {
		value := facts[key]
		if key == "" {
			return fmt.Errorf("%w: key is empty", ErrInvalidFacts)
		}
		if err := value.Validate(); err != nil {
			return fmt.Errorf("%w: key %q: %w", ErrInvalidFacts, key, err)
		}
	}
	return nil
}
