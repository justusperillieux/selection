package selection

import (
	"errors"
	"math"
	"testing"
)

// FR-SEL-05
func TestEvaluateOperatorConstantsAreStable(t *testing.T) {
	tests := []struct {
		operator Operator
		want     string
	}{
		{operator: Exists, want: "exists"},
		{operator: Equal, want: "equal"},
		{operator: NotEqual, want: "not_equal"},
		{operator: In, want: "in"},
		{operator: NotIn, want: "not_in"},
		{operator: GreaterOrEqual, want: "greater_or_equal"},
		{operator: LessOrEqual, want: "less_or_equal"},
		{operator: Contains, want: "contains"},
	}

	for _, test := range tests {
		if got := string(test.operator); got != test.want {
			t.Errorf("operator=%q, want %q", got, test.want)
		}
	}
}

// FR-SEL-04
func TestEvaluateRequirementValidation(t *testing.T) {
	valid := []Requirement{
		{Key: "os", Operator: Exists},
		{Key: "os", Operator: Equal, Values: []Value{String("linux")}},
		{Key: "enabled", Operator: NotEqual, Values: []Value{Boolean(false)}},
		{Key: "os", Operator: In, Values: []Value{String("linux")}},
		{Key: "os", Operator: In, Values: []Value{Number(1), String("linux")}},
		{Key: "os", Operator: NotIn, Values: []Value{String("darwin")}},
		{Key: "cores", Operator: GreaterOrEqual, Values: []Value{Number(8)}},
		{Key: "cores", Operator: LessOrEqual, Values: []Value{Number(8)}},
		{Key: "features", Operator: Contains, Values: []Value{String("gpu")}},
	}
	for _, requirement := range valid {
		if err := requirement.Validate(); err != nil {
			t.Errorf("Validate(%+v)=%v, want nil", requirement, err)
		}
	}

	invalid := []struct {
		name         string
		requirement  Requirement
		wantValueErr bool
	}{
		{name: "empty key", requirement: Requirement{Operator: Exists}},
		{name: "unknown operator", requirement: Requirement{Key: "os", Operator: Operator("unknown")}},
		{name: "exists with value", requirement: Requirement{Key: "os", Operator: Exists, Values: []Value{String("linux")}}},
		{name: "equal without value", requirement: Requirement{Key: "os", Operator: Equal}},
		{name: "equal with two values", requirement: Requirement{Key: "os", Operator: Equal, Values: []Value{String("linux"), String("darwin")}}},
		{name: "not equal without value", requirement: Requirement{Key: "os", Operator: NotEqual}},
		{name: "not equal with two values", requirement: Requirement{Key: "os", Operator: NotEqual, Values: []Value{String("linux"), String("darwin")}}},
		{name: "in without values", requirement: Requirement{Key: "os", Operator: In}},
		{name: "not in without values", requirement: Requirement{Key: "os", Operator: NotIn}},
		{name: "greater or equal without value", requirement: Requirement{Key: "cores", Operator: GreaterOrEqual}},
		{name: "greater or equal with two values", requirement: Requirement{Key: "cores", Operator: GreaterOrEqual, Values: []Value{Number(8), Number(9)}}},
		{name: "greater or equal with string", requirement: Requirement{Key: "cores", Operator: GreaterOrEqual, Values: []Value{String("8")}}},
		{name: "less or equal without value", requirement: Requirement{Key: "cores", Operator: LessOrEqual}},
		{name: "less or equal with two values", requirement: Requirement{Key: "cores", Operator: LessOrEqual, Values: []Value{Number(8), Number(9)}}},
		{name: "less or equal with boolean", requirement: Requirement{Key: "cores", Operator: LessOrEqual, Values: []Value{Boolean(true)}}},
		{name: "contains without value", requirement: Requirement{Key: "features", Operator: Contains}},
		{name: "contains with two values", requirement: Requirement{Key: "features", Operator: Contains, Values: []Value{String("gpu"), String("ssd")}}},
		{name: "contains with number", requirement: Requirement{Key: "features", Operator: Contains, Values: []Value{Number(1)}}},
		{name: "equal with invalid value", requirement: Requirement{Key: "score", Operator: Equal, Values: []Value{Number(math.NaN())}}, wantValueErr: true},
		{name: "in with invalid later value", requirement: Requirement{Key: "os", Operator: In, Values: []Value{String("linux"), {}}}, wantValueErr: true},
	}

	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			err := test.requirement.Validate()
			if !errors.Is(err, ErrInvalidRequirement) {
				t.Fatalf("Validate(%+v)=%v, want ErrInvalidRequirement", test.requirement, err)
			}
			if test.wantValueErr && !errors.Is(err, ErrInvalidValue) {
				t.Fatalf("Validate(%+v)=%v, want nested ErrInvalidValue", test.requirement, err)
			}
		})
	}
}

// FR-SEL-05, FR-SEL-06
func TestEvaluateOperators(t *testing.T) {
	facts := Facts{
		"os":       String("linux"),
		"cores":    Number(8),
		"enabled":  Boolean(true),
		"features": Strings("gpu", "ssd"),
	}
	tests := []struct {
		name        string
		requirement Requirement
		matched     bool
		code        string
	}{
		{name: "exists", requirement: Requirement{Key: "os", Operator: Exists}, matched: true, code: "matched"},
		{name: "equal matched", requirement: Requirement{Key: "os", Operator: Equal, Values: []Value{String("linux")}}, matched: true, code: "matched"},
		{name: "equal not matched", requirement: Requirement{Key: "os", Operator: Equal, Values: []Value{String("darwin")}}, code: "not_matched"},
		{name: "not equal matched", requirement: Requirement{Key: "os", Operator: NotEqual, Values: []Value{String("darwin")}}, matched: true, code: "matched"},
		{name: "not equal not matched", requirement: Requirement{Key: "os", Operator: NotEqual, Values: []Value{String("linux")}}, code: "not_matched"},
		{name: "in matched", requirement: Requirement{Key: "os", Operator: In, Values: []Value{String("darwin"), String("linux")}}, matched: true, code: "matched"},
		{name: "in not matched", requirement: Requirement{Key: "os", Operator: In, Values: []Value{String("darwin"), String("windows")}}, code: "not_matched"},
		{name: "not in matched", requirement: Requirement{Key: "os", Operator: NotIn, Values: []Value{String("darwin"), String("windows")}}, matched: true, code: "matched"},
		{name: "not in not matched", requirement: Requirement{Key: "os", Operator: NotIn, Values: []Value{String("darwin"), String("linux")}}, code: "not_matched"},
		{name: "greater or equal matched", requirement: Requirement{Key: "cores", Operator: GreaterOrEqual, Values: []Value{Number(8)}}, matched: true, code: "matched"},
		{name: "greater or equal not matched", requirement: Requirement{Key: "cores", Operator: GreaterOrEqual, Values: []Value{Number(9)}}, code: "not_matched"},
		{name: "less or equal matched", requirement: Requirement{Key: "cores", Operator: LessOrEqual, Values: []Value{Number(8)}}, matched: true, code: "matched"},
		{name: "less or equal not matched", requirement: Requirement{Key: "cores", Operator: LessOrEqual, Values: []Value{Number(4)}}, code: "not_matched"},
		{name: "contains matched", requirement: Requirement{Key: "features", Operator: Contains, Values: []Value{String("gpu")}}, matched: true, code: "matched"},
		{name: "contains not matched", requirement: Requirement{Key: "features", Operator: Contains, Values: []Value{String("network")}}, code: "not_matched"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reason, err := Evaluate(facts, test.requirement)
			if err != nil {
				t.Fatalf("Evaluate(%+v) error=%v", test.requirement, err)
			}
			assertEvaluateReason(t, reason, test.requirement, test.matched, test.code)
		})
	}
}

// FR-SEL-05
func TestEvaluateMembershipUsesEveryCompatibleHeterogeneousValue(t *testing.T) {
	facts := Facts{"os": String("linux")}
	tests := []struct {
		name        string
		requirement Requirement
		matched     bool
		code        string
	}{
		{
			name:        "in matches compatible value after incompatible value",
			requirement: Requirement{Key: "os", Operator: In, Values: []Value{Number(1), String("linux")}},
			matched:     true,
			code:        "matched",
		},
		{
			name:        "in has compatible non-match",
			requirement: Requirement{Key: "os", Operator: In, Values: []Value{Number(1), String("darwin")}},
			code:        "not_matched",
		},
		{
			name:        "not in ignores incompatible values",
			requirement: Requirement{Key: "os", Operator: NotIn, Values: []Value{Number(1), String("darwin")}},
			matched:     true,
			code:        "matched",
		},
		{
			name:        "not in sees compatible match after incompatible value",
			requirement: Requirement{Key: "os", Operator: NotIn, Values: []Value{Number(1), String("linux")}},
			code:        "not_matched",
		},
		{
			name:        "in has no compatible value",
			requirement: Requirement{Key: "os", Operator: In, Values: []Value{Number(1), Boolean(true)}},
			code:        "kind_mismatch",
		},
		{
			name:        "not in has no compatible value",
			requirement: Requirement{Key: "os", Operator: NotIn, Values: []Value{Number(1), Boolean(true)}},
			code:        "kind_mismatch",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reason, err := Evaluate(facts, test.requirement)
			if err != nil {
				t.Fatalf("Evaluate(%+v) error=%v", test.requirement, err)
			}
			assertEvaluateReason(t, reason, test.requirement, test.matched, test.code)
		})
	}
}

// FR-SEL-06
func TestEvaluateReportsMissingFactsAndKindMismatches(t *testing.T) {
	facts := Facts{
		"os":       String("linux"),
		"cores":    Number(8),
		"enabled":  Boolean(true),
		"features": Strings("gpu"),
	}
	tests := []struct {
		name        string
		requirement Requirement
		code        string
	}{
		{name: "missing exists", requirement: Requirement{Key: "missing", Operator: Exists}, code: "missing_fact"},
		{name: "missing equal", requirement: Requirement{Key: "missing", Operator: Equal, Values: []Value{String("x")}}, code: "missing_fact"},
		{name: "equal kind mismatch", requirement: Requirement{Key: "os", Operator: Equal, Values: []Value{Number(1)}}, code: "kind_mismatch"},
		{name: "not equal kind mismatch", requirement: Requirement{Key: "os", Operator: NotEqual, Values: []Value{Number(1)}}, code: "kind_mismatch"},
		{name: "in kind mismatch", requirement: Requirement{Key: "os", Operator: In, Values: []Value{Number(1)}}, code: "kind_mismatch"},
		{name: "not in kind mismatch", requirement: Requirement{Key: "os", Operator: NotIn, Values: []Value{Number(1)}}, code: "kind_mismatch"},
		{name: "greater or equal kind mismatch", requirement: Requirement{Key: "os", Operator: GreaterOrEqual, Values: []Value{Number(1)}}, code: "kind_mismatch"},
		{name: "less or equal kind mismatch", requirement: Requirement{Key: "enabled", Operator: LessOrEqual, Values: []Value{Number(1)}}, code: "kind_mismatch"},
		{name: "contains kind mismatch", requirement: Requirement{Key: "os", Operator: Contains, Values: []Value{String("linux")}}, code: "kind_mismatch"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reason, err := Evaluate(facts, test.requirement)
			if err != nil {
				t.Fatalf("Evaluate(%+v) error=%v", test.requirement, err)
			}
			assertEvaluateReason(t, reason, test.requirement, false, test.code)
		})
	}
}

// FR-SEL-05
func TestEvaluateEqualitySupportsEveryValueKind(t *testing.T) {
	facts := Facts{
		"name":     String("node-a"),
		"cores":    Number(8),
		"enabled":  Boolean(true),
		"features": Strings("gpu", "ssd"),
	}
	tests := []Requirement{
		{Key: "name", Operator: Equal, Values: []Value{String("node-a")}},
		{Key: "cores", Operator: Equal, Values: []Value{Number(8)}},
		{Key: "enabled", Operator: Equal, Values: []Value{Boolean(true)}},
		{Key: "features", Operator: Equal, Values: []Value{Strings("gpu", "ssd")}},
	}

	for _, requirement := range tests {
		reason, err := Evaluate(facts, requirement)
		if err != nil {
			t.Fatalf("Evaluate(%+v) error=%v", requirement, err)
		}
		assertEvaluateReason(t, reason, requirement, true, "matched")
	}
}

// FR-SEL-07
func TestEvaluateRejectsInvalidFactsAndRequirements(t *testing.T) {
	validRequirement := Requirement{Key: "os", Operator: Exists}
	tests := []struct {
		name             string
		facts            Facts
		requirement      Requirement
		want             error
		wantInvalidValue bool
	}{
		{name: "empty fact key", facts: Facts{"": String("linux")}, requirement: validRequirement, want: ErrInvalidFacts},
		{name: "invalid fact value", facts: Facts{"score": Number(math.Inf(1))}, requirement: validRequirement, want: ErrInvalidFacts, wantInvalidValue: true},
		{name: "invalid requirement", facts: Facts{"os": String("linux")}, requirement: Requirement{Key: "os", Operator: Equal}, want: ErrInvalidRequirement},
		{name: "invalid requirement value", facts: Facts{"os": String("linux")}, requirement: Requirement{Key: "os", Operator: Equal, Values: []Value{{}}}, want: ErrInvalidRequirement, wantInvalidValue: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Evaluate(test.facts, test.requirement)
			if !errors.Is(err, test.want) {
				t.Fatalf("Evaluate error=%v, want %v", err, test.want)
			}
			if test.wantInvalidValue && !errors.Is(err, ErrInvalidValue) {
				t.Fatalf("Evaluate error=%v, want nested ErrInvalidValue", err)
			}
		})
	}
}

func assertEvaluateReason(t *testing.T, got Reason, requirement Requirement, matched bool, code string) {
	t.Helper()
	if got.Key != requirement.Key || got.Operator != requirement.Operator || got.Matched != matched || got.Code != code {
		t.Fatalf("reason=%+v, want {Key:%q Operator:%q Matched:%v Code:%q}", got, requirement.Key, requirement.Operator, matched, code)
	}
}
