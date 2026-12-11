package selection

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// FR-SEL-11, FR-SEL-13
func TestRankFiltersScoresAndTieBreaksByID(t *testing.T) {
	candidates := []Candidate[string]{
		{ID: "b", Value: "second", Facts: Facts{"os": String("linux"), "gpu": Boolean(true)}},
		{ID: "a", Value: "first", Facts: Facts{"os": String("linux"), "gpu": Boolean(true)}},
		{ID: "c", Value: "filtered", Facts: Facts{"os": String("darwin")}},
	}
	requirements := []Requirement{{Key: "os", Operator: Equal, Values: []Value{String("linux")}}}
	rules := []ScoreRule{{
		Name:        "gpu",
		Requirement: Requirement{Key: "gpu", Operator: Equal, Values: []Value{Boolean(true)}},
		Weight:      10,
	}}

	ranked, err := Rank(candidates, requirements, rules)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := rankedIDs(ranked), []string{"a", "b"}; !slices.Equal(got, want) {
		t.Fatalf("ranked IDs=%v, want %v", got, want)
	}
	if ranked[0].Candidate.Value != "first" || ranked[1].Candidate.Value != "second" {
		t.Fatalf("ranked values=(%q,%q), want (first,second)", ranked[0].Candidate.Value, ranked[1].Candidate.Value)
	}
	for _, item := range ranked {
		if item.Score != 10 {
			t.Errorf("candidate %q score=%d, want 10", item.Candidate.ID, item.Score)
		}
		if len(item.Admission) != 1 || !item.Admission[0].Matched || item.Admission[0].Code != "matched" {
			t.Errorf("candidate %q admission=%+v, want one matched reason", item.Candidate.ID, item.Admission)
		}
		if len(item.Scores) != 1 || item.Scores[0].Name != "gpu" || item.Scores[0].Weight != 10 || !item.Scores[0].Reason.Matched {
			t.Errorf("candidate %q scores=%+v, want applied gpu weight", item.Candidate.ID, item.Scores)
		}
	}
}

// FR-SEL-09
func TestRankRejectsEmptyAndDuplicateIDsBeforeEvaluation(t *testing.T) {
	invalidFacts := Facts{"score": Number(math.NaN())}
	invalidRequirements := []Requirement{{Key: "os", Operator: Equal}}
	invalidRules := []ScoreRule{{}}

	tests := []struct {
		name       string
		candidates []Candidate[int]
		context    string
	}{
		{
			name:       "empty ID",
			candidates: []Candidate[int]{{Facts: invalidFacts}},
			context:    "empty",
		},
		{
			name: "duplicate ID",
			candidates: []Candidate[int]{
				{ID: "same", Facts: invalidFacts},
				{ID: "same"},
			},
			context: "same",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Rank(test.candidates, invalidRequirements, invalidRules)
			if !errors.Is(err, ErrDuplicateCandidate) {
				t.Fatalf("Rank error=%v, want %v", err, ErrDuplicateCandidate)
			}
			if errors.Is(err, ErrInvalidFacts) || errors.Is(err, ErrInvalidRequirement) {
				t.Fatalf("Rank error=%v, identity validation must precede evaluation", err)
			}
			if !strings.Contains(err.Error(), test.context) {
				t.Fatalf("Rank error=%q, want context %q", err, test.context)
			}
		})
	}
}

// FR-SEL-10, FR-SEL-16
func TestRankRejectsInvalidFactsRequirementsAndRules(t *testing.T) {
	tests := []struct {
		name       string
		rank       func() error
		want       error
		also       error
		contextual string
	}{
		{
			name: "candidate facts",
			rank: func() error {
				_, err := Rank([]Candidate[int]{{ID: "bad-facts", Facts: Facts{"score": Number(math.Inf(1))}}}, nil, nil)
				return err
			},
			want:       ErrInvalidFacts,
			also:       ErrInvalidValue,
			contextual: "bad-facts",
		},
		{
			name: "admission requirement",
			rank: func() error {
				_, err := Rank([]Candidate[int]{{ID: "candidate"}}, []Requirement{{Key: "os", Operator: Equal}}, nil)
				return err
			},
			want:       ErrInvalidRequirement,
			contextual: "admission requirement 0",
		},
		{
			name: "empty rule name",
			rank: func() error {
				_, err := Rank([]Candidate[int]{{ID: "candidate"}}, nil, []ScoreRule{{
					Requirement: Requirement{Key: "os", Operator: Exists},
				}})
				return err
			},
			want:       ErrInvalidRequirement,
			contextual: "rule 0",
		},
		{
			name: "invalid rule requirement",
			rank: func() error {
				_, err := Rank([]Candidate[int]{{ID: "candidate"}}, nil, []ScoreRule{{
					Name:        "broken",
					Requirement: Requirement{Key: "score", Operator: Equal, Values: []Value{Number(math.NaN())}},
				}})
				return err
			},
			want:       ErrInvalidRequirement,
			also:       ErrInvalidValue,
			contextual: "broken",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.rank()
			if !errors.Is(err, test.want) {
				t.Fatalf("Rank error=%v, want %v", err, test.want)
			}
			if test.also != nil && !errors.Is(err, test.also) {
				t.Fatalf("Rank error=%v, want nested %v", err, test.also)
			}
			if !strings.Contains(err.Error(), test.contextual) {
				t.Fatalf("Rank error=%q, want context %q", err, test.contextual)
			}
		})
	}
}

// FR-SEL-11
func TestRankRecordsAppliedWeightsAndRuleOrder(t *testing.T) {
	candidates := []Candidate[int]{{
		ID: "only",
		Facts: Facts{
			"bonus":   Boolean(true),
			"enabled": Boolean(false),
			"penalty": Boolean(true),
			"kind":    String("one"),
		},
	}}
	rules := []ScoreRule{
		{Name: "positive", Requirement: Requirement{Key: "bonus", Operator: Equal, Values: []Value{Boolean(true)}}, Weight: 10},
		{Name: "unmatched", Requirement: Requirement{Key: "enabled", Operator: Equal, Values: []Value{Boolean(true)}}, Weight: 7},
		{Name: "negative", Requirement: Requirement{Key: "penalty", Operator: Equal, Values: []Value{Boolean(true)}}, Weight: -4},
		{Name: "missing", Requirement: Requirement{Key: "missing", Operator: Exists}, Weight: 99},
		{Name: "mismatch", Requirement: Requirement{Key: "kind", Operator: Equal, Values: []Value{Number(1)}}, Weight: 88},
	}

	ranked, err := Rank(candidates, nil, rules)
	if err != nil {
		t.Fatal(err)
	}
	if len(ranked) != 1 || ranked[0].Score != 6 {
		t.Fatalf("Rank=%+v, want one candidate with score 6", ranked)
	}
	wantNames := []string{"positive", "unmatched", "negative", "missing", "mismatch"}
	wantWeights := []int64{10, 0, -4, 0, 0}
	wantCodes := []string{"matched", "not_matched", "matched", "missing_fact", "kind_mismatch"}
	if len(ranked[0].Scores) != len(rules) {
		t.Fatalf("score reasons=%d, want %d", len(ranked[0].Scores), len(rules))
	}
	for index, score := range ranked[0].Scores {
		if score.Name != wantNames[index] || score.Weight != wantWeights[index] || score.Reason.Code != wantCodes[index] {
			t.Errorf("score reason %d=%+v, want name=%q weight=%d code=%q", index, score, wantNames[index], wantWeights[index], wantCodes[index])
		}
	}
}

// FR-SEL-12
func TestRankRejectsScoreOverflowAndUnderflow(t *testing.T) {
	matched := Requirement{Key: "ready", Operator: Equal, Values: []Value{Boolean(true)}}
	tests := []struct {
		name      string
		weights   []int64
		direction string
	}{
		{name: "positive overflow", weights: []int64{math.MaxInt64, 1}, direction: "overflow"},
		{name: "negative underflow", weights: []int64{math.MinInt64, -1}, direction: "underflow"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rules := []ScoreRule{
				{Name: "boundary", Requirement: matched, Weight: test.weights[0]},
				{Name: "cross-boundary", Requirement: matched, Weight: test.weights[1]},
			}
			ranked, err := Rank([]Candidate[int]{{ID: "candidate", Facts: Facts{"ready": Boolean(true)}}}, nil, rules)
			if !errors.Is(err, ErrInvalidRequirement) {
				t.Fatalf("Rank=(%+v,%v), want error wrapping %v", ranked, err, ErrInvalidRequirement)
			}
			if !strings.Contains(err.Error(), "candidate") || !strings.Contains(err.Error(), test.direction) {
				t.Fatalf("Rank error=%q, want candidate context and %q", err, test.direction)
			}
		})
	}
}

// FR-SEL-11
func TestRankAllowsDuplicateRuleNames(t *testing.T) {
	requirement := Requirement{Key: "ready", Operator: Equal, Values: []Value{Boolean(true)}}
	rules := []ScoreRule{
		{Name: "same", Requirement: requirement, Weight: 2},
		{Name: "same", Requirement: requirement, Weight: 3},
	}
	ranked, err := Rank([]Candidate[int]{{ID: "candidate", Facts: Facts{"ready": Boolean(true)}}}, nil, rules)
	if err != nil {
		t.Fatal(err)
	}
	if len(ranked) != 1 || ranked[0].Score != 5 || len(ranked[0].Scores) != 2 {
		t.Fatalf("Rank=%+v, want both duplicate-name rules applied", ranked)
	}
	if ranked[0].Scores[0].Name != "same" || ranked[0].Scores[1].Name != "same" {
		t.Fatalf("score reasons=%+v, want duplicate names preserved", ranked[0].Scores)
	}
}

// FR-SEL-13, NFR-SEL-01
func TestRankOrderIsDeterministicAcrossCandidatePermutations(t *testing.T) {
	candidates := map[string]Candidate[int]{
		"a": {ID: "a", Facts: Facts{"bonus": Boolean(true), "penalty": Boolean(false)}},
		"b": {ID: "b", Facts: Facts{"bonus": Boolean(true), "penalty": Boolean(false)}},
		"c": {ID: "c", Facts: Facts{"bonus": Boolean(false), "penalty": Boolean(true)}},
		"d": {ID: "d", Facts: Facts{"bonus": Boolean(false), "penalty": Boolean(false)}},
	}
	rules := []ScoreRule{
		{Name: "bonus", Requirement: Requirement{Key: "bonus", Operator: Equal, Values: []Value{Boolean(true)}}, Weight: 10},
		{Name: "penalty", Requirement: Requirement{Key: "penalty", Operator: Equal, Values: []Value{Boolean(true)}}, Weight: -5},
	}
	permutations := [][]string{
		{"a", "b", "c", "d"},
		{"d", "c", "b", "a"},
		{"b", "d", "a", "c"},
		{"c", "a", "d", "b"},
	}
	want := []string{"a", "b", "d", "c"}

	for _, permutation := range permutations {
		input := make([]Candidate[int], 0, len(permutation))
		for _, id := range permutation {
			input = append(input, candidates[id])
		}
		ranked, err := Rank(input, nil, rules)
		if err != nil {
			t.Fatalf("Rank(%v) error=%v", permutation, err)
		}
		if got := rankedIDs(ranked); !slices.Equal(got, want) {
			t.Fatalf("Rank(%v) IDs=%v, want %v", permutation, got, want)
		}
	}
}

// FR-SEL-13
func TestRankReturnsEmptyWhenAllCandidatesAreDenied(t *testing.T) {
	ranked, err := Rank(
		[]Candidate[int]{{ID: "only", Facts: Facts{"ready": Boolean(false)}}},
		[]Requirement{{Key: "ready", Operator: Equal, Values: []Value{Boolean(true)}}},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(ranked) != 0 {
		t.Fatalf("Rank=%+v, want no admitted candidates", ranked)
	}
}

// FR-SEL-15
func TestSelectReturnsTopCandidateOrNoMatch(t *testing.T) {
	t.Run("top candidate", func(t *testing.T) {
		selected, err := Select([]Candidate[string]{{ID: "b", Value: "second"}, {ID: "a", Value: "first"}}, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if selected.Candidate.ID != "a" || selected.Candidate.Value != "first" {
			t.Fatalf("Select=%+v, want candidate a", selected)
		}
	})

	tests := []struct {
		name         string
		candidates   []Candidate[int]
		requirements []Requirement
	}{
		{name: "no candidates"},
		{
			name:         "all denied",
			candidates:   []Candidate[int]{{ID: "only", Facts: Facts{"ready": Boolean(false)}}},
			requirements: []Requirement{{Key: "ready", Operator: Equal, Values: []Value{Boolean(true)}}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Select(test.candidates, test.requirements, nil)
			if !errors.Is(err, ErrNoMatch) {
				t.Fatalf("Select error=%v, want %v", err, ErrNoMatch)
			}
		})
	}
}

// FR-SEL-14
func TestRankClonesOutputsAndPreservesInputs(t *testing.T) {
	candidates := []Candidate[string]{{
		ID:    "node",
		Value: "payload",
		Facts: Facts{"features": Strings("gpu", "ssd"), "zone": String("west")},
	}}
	requirements := []Requirement{{Key: "features", Operator: Equal, Values: []Value{Strings("gpu", "ssd")}}}
	rules := []ScoreRule{{
		Name:        "zone",
		Requirement: Requirement{Key: "zone", Operator: Equal, Values: []Value{String("west")}},
		Weight:      5,
	}}
	wantCandidates := []Candidate[string]{{
		ID:    "node",
		Value: "payload",
		Facts: Facts{"features": Strings("gpu", "ssd"), "zone": String("west")},
	}}
	wantRequirements := []Requirement{{Key: "features", Operator: Equal, Values: []Value{Strings("gpu", "ssd")}}}
	wantRules := []ScoreRule{{
		Name:        "zone",
		Requirement: Requirement{Key: "zone", Operator: Equal, Values: []Value{String("west")}},
		Weight:      5,
	}}

	first, err := Rank(candidates, requirements, rules)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 1 || len(first[0].Admission) != 1 || len(first[0].Scores) != 1 {
		t.Fatalf("first Rank=%+v, want one complete result", first)
	}
	first[0].Candidate.Facts["zone"] = String("east")
	first[0].Candidate.Facts["extra"] = Boolean(true)
	features := first[0].Candidate.Facts["features"]
	features.strings[0] = "cpu"
	first[0].Admission[0].Code = "mutated"
	first[0].Scores[0].Name = "mutated"
	first[0].Scores[0].Reason.Code = "mutated"

	if !reflect.DeepEqual(candidates, wantCandidates) {
		t.Fatalf("candidates mutated: got %+v, want %+v", candidates, wantCandidates)
	}
	if !reflect.DeepEqual(requirements, wantRequirements) {
		t.Fatalf("requirements mutated: got %+v, want %+v", requirements, wantRequirements)
	}
	if !reflect.DeepEqual(rules, wantRules) {
		t.Fatalf("rules mutated: got %+v, want %+v", rules, wantRules)
	}

	second, err := Rank(candidates, requirements, rules)
	if err != nil {
		t.Fatal(err)
	}
	secondZone, ok := second[0].Candidate.Facts["zone"].AsString()
	if !ok || secondZone != "west" {
		t.Fatalf("second output facts=%+v, want original zone", second[0].Candidate.Facts)
	}
	secondFeatures, ok := second[0].Candidate.Facts["features"].AsStrings()
	if !ok || !slices.Equal(secondFeatures, []string{"gpu", "ssd"}) {
		t.Fatalf("second output features=%v, want [gpu ssd]", secondFeatures)
	}
	if second[0].Admission[0].Code != "matched" || second[0].Scores[0].Name != "zone" || second[0].Scores[0].Reason.Code != "matched" {
		t.Fatalf("second output aliased first: %+v", second[0])
	}
}

func rankedIDs[T any](ranked []Ranked[T]) []string {
	ids := make([]string, len(ranked))
	for index, item := range ranked {
		ids[index] = item.Candidate.ID
	}
	return ids
}

// FR-SEL-17
func TestRankWithRejectionsReturnsEveryAdmissionReason(t *testing.T) {
	candidates := []Candidate[int]{
		{ID: "z", Facts: Facts{"ready": Boolean(false)}},
		{ID: "middle", Facts: Facts{"ready": Boolean(true), "zone": String("west")}},
		{ID: "a", Facts: Facts{"zone": String("west")}},
	}
	requirements := []Requirement{
		{Key: "ready", Operator: Equal, Values: []Value{Boolean(true)}},
		{Key: "zone", Operator: Exists},
	}
	ranked, rejected, err := RankWithRejections(candidates, requirements, nil)
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := Rank(candidates, requirements, nil)
	if err != nil || !reflect.DeepEqual(ranked, legacy) || len(ranked) != 1 {
		t.Fatalf("ranking = %+v, legacy ranking = %+v, error = %v", ranked, legacy, err)
	}
	want := []Rejected{
		{ID: "a", Admission: []Reason{
			{Key: "ready", Operator: Equal, Code: "missing_fact"},
			{Key: "zone", Operator: Exists, Matched: true, Code: "matched"},
		}},
		{ID: "z", Admission: []Reason{
			{Key: "ready", Operator: Equal, Code: "not_matched"},
			{Key: "zone", Operator: Exists, Code: "missing_fact"},
		}},
	}
	if !reflect.DeepEqual(rejected, want) {
		t.Fatalf("rejections = %+v, want %+v", rejected, want)
	}
}

// FR-SEL-17
func TestRankWithRejectionsDiscardsPartialResultsOnError(t *testing.T) {
	candidates := []Candidate[int]{
		{ID: "ready", Facts: Facts{"ready": Boolean(true)}},
		{ID: "waiting"},
		{ID: "invalid", Facts: Facts{"": String("invalid key")}},
	}
	ranked, rejected, err := RankWithRejections(candidates, []Requirement{{Key: "ready", Operator: Exists}}, nil)
	if !errors.Is(err, ErrInvalidFacts) || ranked != nil || rejected != nil {
		t.Fatalf("got (%+v, %+v, %v), want no results and ErrInvalidFacts", ranked, rejected, err)
	}
}
