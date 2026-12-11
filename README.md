# selection

`selection` is a Go library for deterministic, explainable admission and
weighted selection of caller-supplied candidates. You describe each candidate
with typed facts, filter candidates with requirements, rank the admitted ones
with weighted score rules, and get back every reason behind the result. It is
for Go developers who place work on nodes, pick a backend or replica, or choose
between any other options by policy and want the same answer for the same
input. The module uses only the standard library.

## Installation

```bash
go get github.com/justusperillieux/selection@v0.2.1
```

Requires Go 1.25 or newer. Import the package as:

```go
import selection "github.com/justusperillieux/selection"
```

## End-to-end example

Candidates carry an application value and typed facts. Admission requirements
filter candidates before matched score rules contribute their weights. `Select`
returns the highest-ranked admitted candidate:

```go
package main

import (
	"fmt"

	selection "github.com/justusperillieux/selection"
)

func main() {
	candidates := []selection.Candidate[string]{
		{
			ID:    "b",
			Value: "node-b",
			Facts: selection.Facts{
				"region": selection.String("eu"),
				"warm":   selection.Boolean(false),
			},
		},
		{
			ID:    "a",
			Value: "node-a",
			Facts: selection.Facts{
				"region": selection.String("eu"),
				"warm":   selection.Boolean(true),
			},
		},
	}
	requirements := []selection.Requirement{{
		Key:      "region",
		Operator: selection.Equal,
		Values:   []selection.Value{selection.String("eu")},
	}}
	rules := []selection.ScoreRule{{
		Name: "warm",
		Requirement: selection.Requirement{
			Key:      "warm",
			Operator: selection.Equal,
			Values:   []selection.Value{selection.Boolean(true)},
		},
		Weight: 10,
	}}

	winner, err := selection.Select(candidates, requirements, rules)
	if err != nil {
		panic(err)
	}
	fmt.Println(winner.Candidate.Value, winner.Score)
	// Output: node-a 10
}
```

## Values and facts

`Value` is a tagged value with no mutable public fields. Construct and inspect
values through the typed API:

| Kind | Constructor | Accessor | Validation |
| --- | --- | --- | --- |
| `KindString` | `String(string)` | `AsString()` | Any string is valid |
| `KindNumber` | `Number(float64)` | `AsNumber()` | Must be finite; NaN and infinities are invalid |
| `KindBoolean` | `Boolean(bool)` | `AsBoolean()` | Both boolean values are valid |
| `KindStrings` | `Strings(...string)` | `AsStrings()` | Ordered string list; input and output slices are copied |

Each accessor returns `(value, true)` only for its matching kind. A zero
`Value` is invalid. `Value.Validate` checks these invariants.

`Facts` is a `map[string]Value`. Keys must be non-empty, while nil and empty fact
maps are valid. `Facts.Validate` checks keys in sorted order so the first
reported invalid key is deterministic. `Facts.Clone` copies the map and any
string-list storage; callers still own and may mutate their original map.

## Requirements and admission

A `Requirement` contains a fact `Key`, an `Operator`, and the operator's
`Values`. `Requirement.Validate` rejects malformed operands. `Evaluate` checks
one requirement and returns a `Reason`. `Admit` evaluates every requirement,
returns every reason in input order, and allows the candidate only when all
requirements match. An empty requirement list allows valid facts.

Reasons contain the key, operator, match result, and one of these explanation
codes:

- `matched` — the requirement matched;
- `not_matched` — compatible values were evaluated but did not match;
- `missing_fact` — the key was absent; or
- `kind_mismatch` — the fact had no compatible operand kind.

Missing facts and kind mismatches are explained negative results, not validation
errors.

### Operators

| Operator | Requirement operands | Fact expectation and match behavior |
| --- | --- | --- |
| `Exists` | No values | Any fact kind; matches when the key exists |
| `Equal` | Exactly one `Value` | Same kind as the fact; exact equality |
| `NotEqual` | Exactly one `Value` | Same kind as the fact; negates exact equality |
| `In` | One or more `Value`s | Matches when the fact equals any same-kind operand |
| `NotIn` | One or more `Value`s | Matches when the fact equals no same-kind operand |
| `GreaterOrEqual` | Exactly one `Number` | Number fact greater than or equal to the operand |
| `LessOrEqual` | Exactly one `Number` | Number fact less than or equal to the operand |
| `Contains` | Exactly one `String` | String-list fact containing that exact element |

Equality supports every value kind. String-list equality is order-sensitive.
`In` and `NotIn` may contain heterogeneous valid values: incompatible values are
ignored, and having no same-kind operand produces `kind_mismatch`.

## Ranking and selection

`Candidate[T]` associates a non-empty unique ID, an application payload, and
facts. `Rank` first applies admission requirements, discards denied candidates,
then evaluates each `ScoreRule` for every admitted candidate.

A score rule requires a non-empty name, a valid requirement, and an `int64`
weight. A matching rule contributes its weight; an unmatched rule contributes
zero. Positive, zero, and negative weights are supported, as are duplicate rule
names. Checked score overflow or underflow returns an error instead of wrapping.

Each `Ranked[T]` result includes:

- the candidate and total score;
- all admission reasons in requirement order; and
- one `ScoreReason` per rule in rule order, including the applied weight and
  explanation. An unmatched rule records an applied weight of zero.

`Select` returns the first ranked result. If no candidate is admitted, it returns
`ErrNoMatch`.

Use `RankWithRejections` when you also need admission reasons for candidates
that failed a requirement. Its second result lists rejected candidate IDs in
ascending order, with all their reasons in requirement order.

## Determinism and ownership

- Candidate IDs must be non-empty and unique. Identity validation happens before
  fact, requirement, or rule evaluation.
- Results sort by descending score, then ascending candidate ID. Input
  permutation therefore cannot change the winner when IDs and candidate data are
  stable.
- Admission reasons preserve requirement order, and score reasons preserve rule
  order. Fact validation reports invalid keys in lexical order.
- Public value constructors and accessors defensively copy string slices.
  `Facts.Clone` copies maps and string-list storage.
- `Rank` does not mutate its candidate, requirement, or rule inputs. Returned
  candidate facts, admission slices, and score-reason slices are independent of
  the inputs and of later calls.
- The generic `Candidate.Value` payload is copied by normal Go assignment. The
  package cannot deep-copy references stored inside an arbitrary `T`; callers
  retain responsibility for those references and for concurrent mutation of
  maps they own.

## Errors

The package exports stable sentinel errors:

| Error | Returned when |
| --- | --- |
| `ErrInvalidValue` | A value has an unknown kind or a non-finite number |
| `ErrInvalidFacts` | A fact key is empty or a contained value is invalid |
| `ErrInvalidRequirement` | A requirement or score rule is malformed, or score arithmetic overflows |
| `ErrDuplicateCandidate` | A candidate ID is empty or appears more than once |
| `ErrNoMatch` | `Select` has no admitted candidate to return |

Use `errors.Is` rather than string comparison or `==`. Errors add candidate,
rule, key, and operand context while preserving their sentinels; for example, an
invalid fact value can match both `ErrInvalidFacts` and `ErrInvalidValue`.

## Scope and non-goals

This module performs synchronous, in-process selection over facts supplied by
the caller. It does not discover resources, fetch or persist facts, provision or
schedule work, retry failures, parse a policy language, or provide randomized or
round-robin balancing. Callers own fact production, payload lifetimes, and any
application-specific policy composition beyond the listed operators.

## Documentation

- API reference: [pkg.go.dev/github.com/justusperillieux/selection](https://pkg.go.dev/github.com/justusperillieux/selection)
- Requirements and design decisions: [docs/README.md](docs/README.md)
  (PRD and ADRs)

## Contributing

Contributions are welcome through pull requests; nothing is pushed to `main`
directly. Read [AGENTS.md](AGENTS.md) first: it describes the docs-first
process, the public API rules and the checks to run before opening a pull
request. Besides those checks, a short fuzz run guards ranking determinism:

```bash
go test -run '^$' -fuzz=FuzzRankDeterministic -fuzztime=5s .
```

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) and
[NOTICE](NOTICE).
