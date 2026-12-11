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
