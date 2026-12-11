package selection

import (
	"errors"
	"math"
	"strings"
	"testing"
)

// FR-SEL-01
func TestValuesKindsUseStableOrdinals(t *testing.T) {
	kinds := []Kind{KindString, KindNumber, KindBoolean, KindStrings}
	for index, kind := range kinds {
		want := Kind(index + 1)
		if kind != want {
			t.Fatalf("kind %d = %d, want %d", index, kind, want)
		}
	}

	if got := (Value{}).Kind(); got != 0 {
		t.Fatalf("zero Value Kind = %d, want 0", got)
	}
}

// FR-SEL-01
func TestValuesConstructorsAndAccessors(t *testing.T) {
	stringValue := String("linux")
	if got := stringValue.Kind(); got != KindString {
		t.Fatalf("String Kind = %d, want %d", got, KindString)
	}
	if got, ok := stringValue.AsString(); !ok || got != "linux" {
		t.Fatalf("String AsString = (%q, %v), want (%q, true)", got, ok, "linux")
	}
	if got, ok := stringValue.AsNumber(); ok || got != 0 {
		t.Fatalf("String AsNumber = (%v, %v), want (0, false)", got, ok)
	}
	if got, ok := stringValue.AsBoolean(); ok || got {
		t.Fatalf("String AsBoolean = (%v, %v), want (false, false)", got, ok)
	}
	if got, ok := stringValue.AsStrings(); ok || got != nil {
		t.Fatalf("String AsStrings = (%v, %v), want (nil, false)", got, ok)
	}

	numberValue := Number(42.5)
	if got := numberValue.Kind(); got != KindNumber {
		t.Fatalf("Number Kind = %d, want %d", got, KindNumber)
	}
	if got, ok := numberValue.AsNumber(); !ok || got != 42.5 {
		t.Fatalf("Number AsNumber = (%v, %v), want (42.5, true)", got, ok)
	}
	if got, ok := numberValue.AsString(); ok || got != "" {
		t.Fatalf("Number AsString = (%q, %v), want (\"\", false)", got, ok)
	}

	booleanValue := Boolean(false)
	if got := booleanValue.Kind(); got != KindBoolean {
		t.Fatalf("Boolean Kind = %d, want %d", got, KindBoolean)
	}
	if got, ok := booleanValue.AsBoolean(); !ok || got {
		t.Fatalf("Boolean AsBoolean = (%v, %v), want (false, true)", got, ok)
	}
	if got, ok := booleanValue.AsNumber(); ok || got != 0 {
		t.Fatalf("Boolean AsNumber = (%v, %v), want (0, false)", got, ok)
	}

	stringsValue := Strings("gpu", "ssd")
	if got := stringsValue.Kind(); got != KindStrings {
		t.Fatalf("Strings Kind = %d, want %d", got, KindStrings)
	}
	if got, ok := stringsValue.AsStrings(); !ok || len(got) != 2 || got[0] != "gpu" || got[1] != "ssd" {
		t.Fatalf("Strings AsStrings = (%v, %v), want ([gpu ssd], true)", got, ok)
	}
	if got, ok := stringsValue.AsBoolean(); ok || got {
		t.Fatalf("Strings AsBoolean = (%v, %v), want (false, false)", got, ok)
	}

	if got, ok := Strings().AsStrings(); !ok || got != nil {
		t.Fatalf("Strings() AsStrings = (%v, %v), want (nil, true)", got, ok)
	}
}

// FR-SEL-01, FR-SEL-02
func TestValuesCopyCollectionsAndRejectNonFiniteNumbers(t *testing.T) {
	source := []string{"gpu", "ssd"}
	value := Strings(source...)
	source[0] = "changed"

	got, ok := value.AsStrings()
	if !ok || got[0] != "gpu" {
		t.Fatalf("AsStrings = (%v, %v), want first value gpu", got, ok)
	}
	got[0] = "mutated"
	again, _ := value.AsStrings()
	if again[0] != "gpu" {
		t.Fatalf("value mutated through accessor: %v", again)
	}

	for _, number := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if err := Number(number).Validate(); !errors.Is(err, ErrInvalidValue) {
			t.Fatalf("Validate(%v) = %v, want ErrInvalidValue", number, err)
		}
	}
}

// FR-SEL-02
func TestValuesValidation(t *testing.T) {
	valid := []Value{
		String(""),
		Number(-math.MaxFloat64),
		Number(0),
		Number(math.MaxFloat64),
		Boolean(false),
		Boolean(true),
		Strings("", "gpu"),
	}
	for _, value := range valid {
		if err := value.Validate(); err != nil {
			t.Fatalf("Validate(%v) = %v, want nil", value.Kind(), err)
		}
	}

	for _, value := range []Value{{}, {kind: Kind(255)}} {
		if err := value.Validate(); !errors.Is(err, ErrInvalidValue) {
			t.Fatalf("Validate(kind %d) = %v, want ErrInvalidValue", value.Kind(), err)
		}
	}
}

// FR-SEL-16
func TestValuesExposeStableErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "invalid value", err: ErrInvalidValue, want: "selection: invalid value"},
		{name: "invalid facts", err: ErrInvalidFacts, want: "selection: invalid facts"},
		{name: "invalid requirement", err: ErrInvalidRequirement, want: "selection: invalid requirement"},
		{name: "duplicate candidate", err: ErrDuplicateCandidate, want: "selection: duplicate candidate"},
		{name: "no match", err: ErrNoMatch, want: "selection: no match"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.err.Error(); got != test.want {
				t.Fatalf("error = %q, want %q", got, test.want)
			}
		})
	}
}

// FR-SEL-03
func TestFactsCloneAndValidation(t *testing.T) {
	facts := Facts{"os": String("linux")}
	clone := facts.Clone()
	delete(clone, "os")
	if _, ok := facts["os"]; !ok {
		t.Fatal("clone mutated source map")
	}

	if err := (Facts{"": String("linux")}).Validate(); !errors.Is(err, ErrInvalidFacts) {
		t.Fatalf("Validate = %v, want ErrInvalidFacts", err)
	}
}

// FR-SEL-03
func TestFactsCloneDeepCopiesStringSlices(t *testing.T) {
	facts := Facts{
		"features": Strings("gpu", "ssd"),
		"os":       String("linux"),
	}
	clone := facts.Clone()

	clonedFeatures := clone["features"]
	clonedFeatures.strings[0] = "changed"
	originalFeatures, _ := facts["features"].AsStrings()
	if originalFeatures[0] != "gpu" {
		t.Fatalf("clone string mutation changed source: %v", originalFeatures)
	}

	originalFeaturesValue := facts["features"]
	originalFeaturesValue.strings[1] = "changed"
	stillCloned, _ := clone["features"].AsStrings()
	if stillCloned[1] != "ssd" {
		t.Fatalf("source string mutation changed clone: %v", stillCloned)
	}

	clone["os"] = String("darwin")
	originalOS, _ := facts["os"].AsString()
	if originalOS != "linux" {
		t.Fatalf("clone value mutation changed source: %q", originalOS)
	}

	var nilFacts Facts
	if got := nilFacts.Clone(); got != nil {
		t.Fatalf("nil Facts Clone = %#v, want nil", got)
	}
}

// FR-SEL-03, FR-SEL-16
func TestFactsValidation(t *testing.T) {
	valid := []Facts{
		nil,
		{},
		{"os": String("linux"), "cores": Number(8), "gpu": Boolean(true), "features": Strings("ssd")},
	}
	for _, facts := range valid {
		if err := facts.Validate(); err != nil {
			t.Fatalf("Validate(%v) = %v, want nil", facts, err)
		}
	}

	err := (Facts{"score": Number(math.NaN())}).Validate()
	if !errors.Is(err, ErrInvalidFacts) {
		t.Fatalf("Validate invalid value = %v, want ErrInvalidFacts", err)
	}
	if !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("Validate invalid value = %v, want ErrInvalidValue", err)
	}
	if !strings.Contains(err.Error(), "score") {
		t.Fatalf("Validate invalid value = %q, want failing key", err)
	}
}

// FR-SEL-03, NFR-SEL-01
func TestFactsValidationUsesFirstInvalidKeyDeterministically(t *testing.T) {
	facts := Facts{
		"zeta":   Value{},
		"middle": Number(math.NaN()),
		"alpha":  Value{kind: Kind(255)},
	}

	for attempt := 0; attempt < 100; attempt++ {
		err := facts.Validate()
		if err == nil {
			t.Fatalf("Validate attempt %d = nil, want invalid key alpha", attempt)
		}
		if !strings.Contains(err.Error(), `key "alpha"`) {
			t.Fatalf("Validate attempt %d = %q, want first invalid key alpha", attempt, err)
		}
	}
}
