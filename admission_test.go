package selection

import (
	"errors"
	"math"
	"testing"
)

// FR-SEL-08
func TestAdmitReturnsEveryReasonInRequirementOrder(t *testing.T) {
	requirements := []Requirement{
		{Key: "os", Operator: Equal, Values: []Value{String("linux")}},
		{Key: "cores", Operator: LessOrEqual, Values: []Value{Number(4)}},
	}
	decision, err := Admit(Facts{"os": String("linux"), "cores": Number(8)}, requirements)
	if err != nil {
		t.Fatalf("Admit error=%v", err)
	}
	if decision.Allowed {
		t.Fatal("Admit Allowed=true, want false")
	}
	if len(decision.Reasons) != 2 {
		t.Fatalf("Admit Reasons=%v, want 2 reasons", decision.Reasons)
	}
	assertEvaluateReason(t, decision.Reasons[0], requirements[0], true, "matched")
	assertEvaluateReason(t, decision.Reasons[1], requirements[1], false, "not_matched")
}

// FR-SEL-08
func TestAdmitAllowsOnlyWhenEveryReasonMatches(t *testing.T) {
	facts := Facts{"os": String("linux"), "cores": Number(8)}
	tests := []struct {
		name         string
		requirements []Requirement
		allowed      bool
	}{
		{name: "no requirements", allowed: true},
		{
			name: "all match",
			requirements: []Requirement{
				{Key: "os", Operator: Exists},
				{Key: "cores", Operator: GreaterOrEqual, Values: []Value{Number(8)}},
			},
			allowed: true,
		},
		{
			name: "one does not match",
			requirements: []Requirement{
				{Key: "os", Operator: Exists},
				{Key: "cores", Operator: GreaterOrEqual, Values: []Value{Number(9)}},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision, err := Admit(facts, test.requirements)
			if err != nil {
				t.Fatalf("Admit error=%v", err)
			}
			if decision.Allowed != test.allowed {
				t.Fatalf("Admit Allowed=%v, want %v", decision.Allowed, test.allowed)
			}
			if len(decision.Reasons) != len(test.requirements) {
				t.Fatalf("Admit Reasons=%d, want %d", len(decision.Reasons), len(test.requirements))
			}
		})
	}
}

// FR-SEL-08
func TestAdmitIncludesNegativeReasonsWithoutShortCircuiting(t *testing.T) {
	facts := Facts{
		"os":       String("linux"),
		"cores":    Number(8),
		"features": Strings("gpu"),
	}
	requirements := []Requirement{
		{Key: "missing", Operator: Exists},
		{Key: "os", Operator: Equal, Values: []Value{Number(1)}},
		{Key: "cores", Operator: LessOrEqual, Values: []Value{Number(4)}},
		{Key: "features", Operator: Contains, Values: []Value{String("gpu")}},
	}

	decision, err := Admit(facts, requirements)
	if err != nil {
		t.Fatalf("Admit error=%v", err)
	}
	if decision.Allowed {
		t.Fatal("Admit Allowed=true, want false")
	}
	wantCodes := []string{"missing_fact", "kind_mismatch", "not_matched", "matched"}
	if len(decision.Reasons) != len(wantCodes) {
		t.Fatalf("Admit Reasons=%d, want %d", len(decision.Reasons), len(wantCodes))
	}
	for index, code := range wantCodes {
		assertEvaluateReason(t, decision.Reasons[index], requirements[index], code == "matched", code)
	}
}

// FR-SEL-08
func TestAdmitRejectsInvalidFactsAndRequirements(t *testing.T) {
	tests := []struct {
		name         string
		facts        Facts
		requirements []Requirement
		want         error
	}{
		{
			name:         "invalid facts",
			facts:        Facts{"score": Number(math.NaN())},
			requirements: []Requirement{{Key: "score", Operator: Exists}},
			want:         ErrInvalidFacts,
		},
		{
			name:         "invalid requirement",
			facts:        Facts{"os": String("linux")},
			requirements: []Requirement{{Key: "os", Operator: Equal}},
			want:         ErrInvalidRequirement,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Admit(test.facts, test.requirements)
			if !errors.Is(err, test.want) {
				t.Fatalf("Admit error=%v, want %v", err, test.want)
			}
		})
	}
}

// FR-SEL-08
func TestAdmitReturnsIndependentReasonSlices(t *testing.T) {
	facts := Facts{"os": String("linux")}
	requirements := []Requirement{{Key: "os", Operator: Exists}}

	first, err := Admit(facts, requirements)
	if err != nil {
		t.Fatalf("first Admit error=%v", err)
	}
	second, err := Admit(facts, requirements)
	if err != nil {
		t.Fatalf("second Admit error=%v", err)
	}

	first.Reasons[0].Code = "mutated"
	if second.Reasons[0].Code != "matched" {
		t.Fatalf("second Admit reason mutated through first result: %+v", second.Reasons[0])
	}
	if requirements[0].Key != "os" || requirements[0].Operator != Exists || len(requirements[0].Values) != 0 {
		t.Fatalf("requirements mutated by Admit: %+v", requirements)
	}
}
