package selection

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

type Candidate[T any] struct {
	ID    string
	Value T
	Facts Facts
}

type ScoreRule struct {
	Name        string
	Requirement Requirement
	Weight      int64
}

type ScoreReason struct {
	Name   string
	Weight int64
	Reason Reason
}

type Ranked[T any] struct {
	Candidate Candidate[T]
	Score     int64
	Admission []Reason
	Scores    []ScoreReason
}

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
