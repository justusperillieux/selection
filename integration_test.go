package selection_test

import (
	"testing"

	selection "github.com/justusperillieux/selection"
)

// FR-SEL-08, FR-SEL-11, FR-SEL-13, FR-SEL-15
func TestPublicSelectionPipeline(t *testing.T) {
	candidates := []selection.Candidate[string]{
		{
			ID:    "node-b",
			Value: "standby",
			Facts: selection.Facts{
				"region":   selection.String("eu"),
				"warm":     selection.Boolean(false),
				"features": selection.Strings("ssd"),
			},
		},
		{
			ID:    "node-a",
			Value: "preferred",
			Facts: selection.Facts{
				"region":   selection.String("eu"),
				"warm":     selection.Boolean(true),
				"features": selection.Strings("gpu", "ssd"),
			},
		},
		{
			ID:    "node-c",
			Value: "wrong-region",
			Facts: selection.Facts{
				"region":   selection.String("us"),
				"warm":     selection.Boolean(true),
				"features": selection.Strings("gpu"),
			},
		},
	}
	requirements := []selection.Requirement{
		{Key: "region", Operator: selection.Equal, Values: []selection.Value{selection.String("eu")}},
	}
	rules := []selection.ScoreRule{
		{
			Name:        "warm",
			Requirement: selection.Requirement{Key: "warm", Operator: selection.Equal, Values: []selection.Value{selection.Boolean(true)}},
			Weight:      10,
		},
		{
			Name:        "gpu",
			Requirement: selection.Requirement{Key: "features", Operator: selection.Contains, Values: []selection.Value{selection.String("gpu")}},
			Weight:      5,
		},
	}

	for _, candidate := range candidates {
		if err := candidate.Facts.Validate(); err != nil {
			t.Fatalf("candidate %q facts: %v", candidate.ID, err)
		}
	}
	if err := requirements[0].Validate(); err != nil {
		t.Fatalf("requirement validation: %v", err)
	}
	decision, err := selection.Admit(candidates[1].Facts, requirements)
	if err != nil {
		t.Fatalf("Admit: %v", err)
	}
	if !decision.Allowed || len(decision.Reasons) != 1 || decision.Reasons[0].Code != "matched" {
		t.Fatalf("Admit=%+v, want one matched reason", decision)
	}

	ranked, err := selection.Rank(candidates, requirements, rules)
	if err != nil {
		t.Fatalf("Rank: %v", err)
	}
	if len(ranked) != 2 {
		t.Fatalf("Rank returned %d candidates, want 2", len(ranked))
	}
	if ranked[0].Candidate.ID != "node-a" || ranked[0].Score != 15 || ranked[1].Candidate.ID != "node-b" || ranked[1].Score != 0 {
		t.Fatalf("Rank=%+v, want node-a/15 then node-b/0", ranked)
	}

	winner, err := selection.Select(candidates, requirements, rules)
	if err != nil {
		t.Fatalf("Select: %v", err)
	}
	if winner.Candidate.ID != ranked[0].Candidate.ID || winner.Candidate.Value != "preferred" || winner.Score != ranked[0].Score {
		t.Fatalf("Select=%+v, want ranked winner %+v", winner, ranked[0])
	}
}
