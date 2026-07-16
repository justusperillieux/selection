package selection

import (
	"fmt"
	"math"
	"slices"
)

type Kind uint8

const (
	KindString Kind = iota + 1
	KindNumber
	KindBoolean
	KindStrings
)

type Value struct {
	kind    Kind
	text    string
	number  float64
	boolean bool
	strings []string
}

func String(value string) Value {
	return Value{kind: KindString, text: value}
}

func Number(value float64) Value {
	return Value{kind: KindNumber, number: value}
}

func Boolean(value bool) Value {
	return Value{kind: KindBoolean, boolean: value}
}

func Strings(values ...string) Value {
	return Value{kind: KindStrings, strings: slices.Clone(values)}
}

func (value Value) Kind() Kind {
	return value.kind
}

func (value Value) AsString() (string, bool) {
	if value.kind != KindString {
		return "", false
	}
	return value.text, true
}

func (value Value) AsNumber() (float64, bool) {
	if value.kind != KindNumber {
		return 0, false
	}
	return value.number, true
}

func (value Value) AsBoolean() (bool, bool) {
	if value.kind != KindBoolean {
		return false, false
	}
	return value.boolean, true
}

func (value Value) AsStrings() ([]string, bool) {
	if value.kind != KindStrings {
		return nil, false
	}
	return slices.Clone(value.strings), true
}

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

type Facts map[string]Value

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
