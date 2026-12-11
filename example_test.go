package selection_test

import (
	"fmt"

	selection "github.com/justusperillieux/selection"
)

// FR-SEL-15
func ExampleSelect() {
	candidates := []selection.Candidate[string]{
		{ID: "b", Value: "node-b", Facts: selection.Facts{"region": selection.String("eu"), "warm": selection.Boolean(false)}},
		{ID: "a", Value: "node-a", Facts: selection.Facts{"region": selection.String("eu"), "warm": selection.Boolean(true)}},
	}
	winner, _ := selection.Select(
		candidates,
		[]selection.Requirement{{Key: "region", Operator: selection.Equal, Values: []selection.Value{selection.String("eu")}}},
		[]selection.ScoreRule{{Name: "warm", Requirement: selection.Requirement{Key: "warm", Operator: selection.Equal, Values: []selection.Value{selection.Boolean(true)}}, Weight: 10}},
	)
	fmt.Println(winner.Candidate.Value, winner.Score)
	// Output: node-a 10
}

func ExampleRankWithRejections() {
	candidates := []selection.Candidate[string]{
		{ID: "runner-a", Facts: selection.Facts{"ready": selection.Boolean(true)}},
		{ID: "runner-b"},
	}
	requirements := []selection.Requirement{{Key: "ready", Operator: selection.Exists}}
	ranked, rejected, err := selection.RankWithRejections(candidates, requirements, nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(ranked[0].Candidate.ID)
	fmt.Println(rejected[0].ID, rejected[0].Admission[0].Code)
	// Output:
	// runner-a
	// runner-b missing_fact
}
