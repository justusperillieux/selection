package selection

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Candidate is one option to rank. ID must be non-empty and unique among the
// candidates passed to Rank or Select; Value is the caller's payload.
type Candidate[T any] struct {
	ID    string
	Value T
	Facts Facts
}

// ScoreRule adds Weight to a candidate's score when Requirement matches its
// facts. Name must be non-empty but need not be unique; Weight may be
// negative.
type ScoreRule struct {
	Name        string
	Requirement Requirement
	Weight      int64
}

// ScoreReason explains one ScoreRule for one candidate. Weight is the weight
// applied: the rule's weight if it matched, otherwise zero.
type ScoreReason struct {
	Name   string
	Weight int64
	Reason Reason
}

// Ranked is one admitted candidate with its total score, its admission
// reasons in requirement order and one ScoreReason per rule in rule order.
// Its Facts and slices are independent of the inputs.
type Ranked[T any] struct {
	Candidate Candidate[T]
	Score     int64
	Admission []Reason
	Scores    []ScoreReason
}

// Rank admits the candidates whose facts satisfy every requirement, scores each
// admitted candidate with rules, and returns them by descending score and then
// ascending ID. Denied candidates are omitted; if none is admitted the result
// is empty.
//
// Candidate IDs are checked first (ErrDuplicateCandidate), then the
// requirements and rules (ErrInvalidRequirement), then each candidate's facts
// (ErrInvalidFacts). A score that would overflow or underflow int64 returns an
// error matching ErrInvalidRequirement. Rank does not mutate its inputs; the
// payload T is copied by assignment.
func Rank[T any](candidates []Candidate[T], requirements []Requirement, rules []ScoreRule) ([]Ranked[T], error) {
	if err := validateCandidateIDs(candidates); err != nil {
		return nil, err
	}
	if err := validateRankingRequirements(requirements, rules); err != nil {
		return nil, err
	}

	ranked := make([]Ranked[T], 0, len(candidates))
	for _, candidate := range candidates {
		decision, err := Admit(candidate.Facts, requirements)
		if err != nil {
			return nil, fmt.Errorf("selection: candidate %q: %w", candidate.ID, err)
		}
		if !decision.Allowed {
			continue
		}

		rankedCandidate := candidate
		rankedCandidate.Facts = candidate.Facts.Clone()
		item := Ranked[T]{
			Candidate: rankedCandidate,
			Admission: slices.Clone(decision.Reasons),
			Scores:    make([]ScoreReason, 0, len(rules)),
		}
		for index, rule := range rules {
			reason, err := Evaluate(candidate.Facts, rule.Requirement)
			if err != nil {
				return nil, fmt.Errorf("selection: candidate %q score rule %d %q: %w", candidate.ID, index, rule.Name, err)
			}
			appliedWeight := int64(0)
			if reason.Matched {
				direction := ""
				switch {
				case rule.Weight > 0 && item.Score > math.MaxInt64-rule.Weight:
					direction = "overflow"
				case rule.Weight < 0 && item.Score < math.MinInt64-rule.Weight:
					direction = "underflow"
				}
				if direction != "" {
					return nil, fmt.Errorf("selection: candidate %q score %s applying rule %d %q: %w", candidate.ID, direction, index, rule.Name, ErrInvalidRequirement)
				}
				appliedWeight = rule.Weight
				item.Score += appliedWeight
			}
			item.Scores = append(item.Scores, ScoreReason{
				Name:   rule.Name,
				Weight: appliedWeight,
				Reason: reason,
			})
		}
		ranked = append(ranked, item)
	}

	slices.SortStableFunc(ranked, func(left, right Ranked[T]) int {
		if order := cmp.Compare(right.Score, left.Score); order != 0 {
			return order
		}
		return cmp.Compare(left.Candidate.ID, right.Candidate.ID)
	})
	return ranked, nil
}

// Select returns the first result of Rank, or ErrNoMatch if no candidate is
// admitted. Errors from Rank are returned unchanged.
func Select[T any](candidates []Candidate[T], requirements []Requirement, rules []ScoreRule) (Ranked[T], error) {
	ranked, err := Rank(candidates, requirements, rules)
	if err != nil {
		return Ranked[T]{}, err
	}
	if len(ranked) == 0 {
		return Ranked[T]{}, ErrNoMatch
	}
	return ranked[0], nil
}

func validateCandidateIDs[T any](candidates []Candidate[T]) error {
	seen := make(map[string]int, len(candidates))
	for index, candidate := range candidates {
		if candidate.ID == "" {
			return fmt.Errorf("%w: candidate %d has empty ID", ErrDuplicateCandidate, index)
		}
		if previous, ok := seen[candidate.ID]; ok {
			return fmt.Errorf("%w: candidate ID %q appears at indexes %d and %d", ErrDuplicateCandidate, candidate.ID, previous, index)
		}
		seen[candidate.ID] = index
	}
	return nil
}

func validateRankingRequirements(requirements []Requirement, rules []ScoreRule) error {
	for index, requirement := range requirements {
		if err := requirement.Validate(); err != nil {
			return fmt.Errorf("selection: admission requirement %d: %w", index, err)
		}
	}
	for index, rule := range rules {
		if rule.Name == "" {
			return fmt.Errorf("%w: score rule %d has empty name", ErrInvalidRequirement, index)
		}
		if err := rule.Requirement.Validate(); err != nil {
			return fmt.Errorf("selection: score rule %d %q: %w", index, rule.Name, err)
		}
	}
	return nil
}
