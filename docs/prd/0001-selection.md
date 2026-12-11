# PRD 0001: selection

| Field | Value |
|---|---|
| Status | Accepted |
| Implementation | Complete |
| Owners | Justus Perillieux |
| Related ADRs | ADR-0001 |
| Last updated | 2026-12-11 |

Recorded retrospectively for the first public release; describes the
library as implemented.

## 1. Problem and context

Programs that place work or route requests choose one option from several:
a node for a job, a replica for a request, a region for a deployment. The
choice usually follows a policy of hard constraints ("must be in the EU",
"must have a GPU") and soft preferences ("prefer warm nodes"). Hand-written
selection code tends to mix the two, depend on input or map iteration order,
and give no account of why an option won or was rejected, which makes
placement decisions hard to test, debug and explain to users.

selection answers this once for facts the caller already has: typed fact
values, requirements that admit or deny a candidate, weighted score rules
that rank the admitted ones, and a deterministic order with an explanation
for every requirement and rule.

## 2. Users and use cases

- As a **scheduler author**, I want to filter nodes by required facts and
  rank the rest by weighted preferences, so that placement follows a policy
  instead of ad hoc code.
- As an **operator**, I want every admission and score decision explained
  with a stable code, so that I can show why a candidate was rejected or
  preferred.
- As a **test author**, I want the same inputs to give the same winner
  regardless of input order, so that placement tests are reproducible.
- As a **library user**, I want to attach my own payload type to each
  candidate and get it back with the result, without converting it to a
  library type.

## 3. Goals and non-goals

### Goals
- G1 Typed, validated fact values with no mutable public state.
- G2 A small, fixed operator set with explicit, documented kind rules.
- G3 Explanations for every admission requirement and score rule.
- G4 Deterministic ranking independent of input order.
- G5 Pure, synchronous functions over caller-owned data, with stable
  sentinel errors and only the standard library.

### Non-goals
- NG1 Discovering resources or fetching, caching or persisting facts; the
  caller supplies facts.
- NG2 Provisioning, scheduling or retrying work; selection only chooses.
- NG3 A policy language or parser; requirements and rules are Go values.
- NG4 Randomized, round-robin or load-aware balancing.
- NG5 Deep-copying references inside the caller's payload type `T`.

## 4. Functional requirements

| ID | Requirement | Priority (MUST/SHOULD/MAY) |
|---|---|---|
| FR-SEL-01 | `Value` is a tagged value of kind `KindString`, `KindNumber`, `KindBoolean` or `KindStrings` (stable ordinals 1 to 4) with no exported fields. `String`, `Number`, `Boolean` and `Strings` construct values; `AsString`, `AsNumber`, `AsBoolean` and `AsStrings` return the value and `true` for the matching kind, and the zero value and `false` otherwise. `Strings` and `AsStrings` copy the slice. | MUST |
| FR-SEL-02 | `Value.Validate` returns an error matching `ErrInvalidValue` for an unknown kind (including the zero `Value`) and for NaN or infinite numbers; every other value is valid. | MUST |
| FR-SEL-03 | `Facts` is a `map[string]Value`. `Facts.Validate` accepts nil and empty maps, checks keys in sorted order and reports the first empty key (`ErrInvalidFacts`) or invalid value (`ErrInvalidFacts` and `ErrInvalidValue`, with the key in the message). `Facts.Clone` returns nil for nil and otherwise a copy that shares no map or string-list storage with the original. | MUST |
| FR-SEL-04 | `Requirement.Validate` returns an error matching `ErrInvalidRequirement` when `Key` is empty, the operator is unknown, `Exists` has values, `Equal`, `NotEqual`, `GreaterOrEqual`, `LessOrEqual` or `Contains` does not have exactly one value, `In` or `NotIn` has no value, a value is invalid (also matching `ErrInvalidValue`), `GreaterOrEqual`/`LessOrEqual` has a non-number value, or `Contains` has a non-string value. | MUST |
| FR-SEL-05 | Operators have the stable string values `exists`, `equal`, `not_equal`, `in`, `not_in`, `greater_or_equal`, `less_or_equal` and `contains`. `Exists` matches any present fact. `Equal`/`NotEqual` compare with the single value of the same kind (string lists order-sensitively). `In`/`NotIn` compare with every value of the fact's kind and ignore the others. `GreaterOrEqual`/`LessOrEqual` compare number facts. `Contains` matches a string-list fact holding exactly the string value. | MUST |
| FR-SEL-06 | Each evaluation produces a `Reason` with the requirement's key and operator, `Matched`, and a `Code` of `matched`, `not_matched`, `missing_fact` (key absent) or `kind_mismatch` (no value of a kind the operator can compare with the fact). Missing facts and kind mismatches are negative results, never errors. | MUST |
| FR-SEL-07 | `Evaluate` validates the facts and then the requirement and returns their error, or the `Reason` for the requirement. | MUST |
| FR-SEL-08 | `Admit` validates the facts, evaluates every requirement without short-circuiting, returns one reason per requirement in requirement order and sets `Allowed` only if all match; an empty requirement list allows valid facts. An invalid facts map or requirement returns an error and an empty `Decision`. Returned reason slices are independent between calls. | MUST |
| FR-SEL-09 | `Rank` and `Select` reject a candidate with an empty ID or an ID that appears more than once with `ErrDuplicateCandidate`, naming the indexes, before validating or evaluating anything else. | MUST |
| FR-SEL-10 | `Rank` then validates every admission requirement and score rule (non-empty name, valid requirement) and returns `ErrInvalidRequirement` with the requirement index or rule index and name; invalid candidate facts return `ErrInvalidFacts` with the candidate ID. | MUST |
| FR-SEL-11 | For each admitted candidate, every `ScoreRule` is evaluated in rule order: a matching rule adds its `int64` weight (positive, zero or negative), a non-matching rule adds zero. Each `Ranked` result records the total `Score`, its admission reasons and one `ScoreReason` per rule with the applied weight and the rule's `Reason`. Rule names need not be unique. | MUST |
| FR-SEL-12 | A score that would overflow or underflow `int64` returns an error matching `ErrInvalidRequirement` that names the candidate and rule; scores never wrap. | MUST |
| FR-SEL-13 | `Rank` omits denied candidates and orders the admitted ones by descending score, then ascending candidate ID. If no candidate is admitted, it returns an empty result and no error. | MUST |
| FR-SEL-14 | `Rank` does not mutate its candidate, requirement or rule inputs. Returned candidate facts and admission and score-reason slices share no storage with the inputs or with other calls. The payload `Value` of type `T` is copied by assignment only. | MUST |
| FR-SEL-15 | `Select` returns the first result of `Rank`, `ErrNoMatch` when there are no candidates or none is admitted, and any `Rank` error unchanged. | MUST |
| FR-SEL-16 | The sentinel errors `ErrInvalidValue`, `ErrInvalidFacts`, `ErrInvalidRequirement`, `ErrDuplicateCandidate` and `ErrNoMatch` have stable messages, and every returned error keeps its sentinels reachable through `errors.Is` while adding context. | MUST |
| FR-SEL-17 | `RankWithRejections` returns the usual ranking and a list of rejected candidate IDs in ascending order, with every admission reason in requirement order. It does not score rejected candidates. On error neither list is returned. | MUST |

## 5. Non-functional requirements

| ID | Requirement | Measure |
|---|---|---|
| NFR-SEL-01 | Determinism: the ranking order depends only on scores and candidate IDs, never on input order, and fact validation reports keys in lexical order. | `FuzzRankDeterministic`, `TestRankOrderIsDeterministicAcrossCandidatePermutations`, `TestFactsValidationUsesFirstInvalidKeyDeterministically`; CI runs the fuzz target for 5 s. |
| NFR-SEL-02 | Dependencies: standard library only. | `go.mod` has no `require`; CI dependency-boundary step; `TestModuleHasNoRequirementsOrLocalOverrides`. |
| NFR-SEL-03 | Minimum Go version 1.25; no `replace` directives or committed `go.work`. | `TestModuleDeclaresGo125`, `TestReadmeDeclaresGo125`, `TestModuleHasNoRequirementsOrLocalOverrides`; CI matrix `1.25.x`, `oldstable`, `stable`. |
| NFR-SEL-04 | Concurrency safety: functions keep no shared state and are safe for concurrent use while callers do not mutate the inputs. | Code review; `go test -race -count=1 ./...` in CI. |
| NFR-SEL-05 | The package performs no I/O and never logs. | Code review. |

## 6. API sketch

```go
package selection

type Kind uint8 // KindString, KindNumber, KindBoolean, KindStrings
type Value struct{ /* unexported */ }
func String(string) Value
func Number(float64) Value
func Boolean(bool) Value
func Strings(...string) Value
func (Value) Kind() Kind
func (Value) AsString() (string, bool)
func (Value) AsNumber() (float64, bool)
func (Value) AsBoolean() (bool, bool)
func (Value) AsStrings() ([]string, bool)
func (Value) Validate() error

type Facts map[string]Value
func (Facts) Clone() Facts
func (Facts) Validate() error

type Operator string // Exists, Equal, NotEqual, In, NotIn, GreaterOrEqual, LessOrEqual, Contains
type Requirement struct { Key string; Operator Operator; Values []Value }
func (Requirement) Validate() error
type Reason struct { Key string; Operator Operator; Matched bool; Code string }
func Evaluate(Facts, Requirement) (Reason, error)

type Decision struct { Allowed bool; Reasons []Reason }
func Admit(Facts, []Requirement) (Decision, error)

type Candidate[T any] struct { ID string; Value T; Facts Facts }
type ScoreRule struct { Name string; Requirement Requirement; Weight int64 }
type ScoreReason struct { Name string; Weight int64; Reason Reason }
type Ranked[T any] struct {
	Candidate Candidate[T]; Score int64
	Admission []Reason; Scores []ScoreReason
}
func Rank[T any]([]Candidate[T], []Requirement, []ScoreRule) ([]Ranked[T], error)
type Rejected struct { ID string; Admission []Reason }
func RankWithRejections[T any]([]Candidate[T], []Requirement, []ScoreRule) ([]Ranked[T], []Rejected, error)
func Select[T any]([]Candidate[T], []Requirement, []ScoreRule) (Ranked[T], error)

var ErrInvalidValue, ErrInvalidFacts, ErrInvalidRequirement,
	ErrDuplicateCandidate, ErrNoMatch error
```

## 7. Acceptance criteria

| Criterion | Requirement(s) | Test(s) |
|---|---|---|
| Kinds, constructors, accessors and slice copies | FR-SEL-01 | `TestValuesKindsUseStableOrdinals`, `TestValuesConstructorsAndAccessors`, `TestValuesCopyCollectionsAndRejectNonFiniteNumbers` |
| Unknown kinds and non-finite numbers are invalid | FR-SEL-02 | `TestValuesValidation`, `TestValuesCopyCollectionsAndRejectNonFiniteNumbers` |
| Facts validation order and deep clone | FR-SEL-03, NFR-SEL-01 | `TestFactsCloneAndValidation`, `TestFactsCloneDeepCopiesStringSlices`, `TestFactsValidation`, `TestFactsValidationUsesFirstInvalidKeyDeterministically` |
| Malformed requirements are rejected | FR-SEL-04 | `TestEvaluateRequirementValidation` |
| Operator strings and matching rules | FR-SEL-05 | `TestEvaluateOperatorConstantsAreStable`, `TestEvaluateOperators`, `TestEvaluateEqualitySupportsEveryValueKind`, `TestEvaluateMembershipUsesEveryCompatibleHeterogeneousValue` |
| Explanation codes; missing facts and kind mismatches are not errors | FR-SEL-06 | `TestEvaluateReportsMissingFactsAndKindMismatches`, `TestEvaluateOperators` |
| Evaluate validates its inputs | FR-SEL-07 | `TestEvaluateRejectsInvalidFactsAndRequirements` |
| Admission reasons, order and decision | FR-SEL-08 | `TestAdmitReturnsEveryReasonInRequirementOrder`, `TestAdmitAllowsOnlyWhenEveryReasonMatches`, `TestAdmitIncludesNegativeReasonsWithoutShortCircuiting`, `TestAdmitRejectsInvalidFactsAndRequirements`, `TestAdmitReturnsIndependentReasonSlices` |
| Candidate identity is checked first | FR-SEL-09 | `TestRankRejectsEmptyAndDuplicateIDsBeforeEvaluation` |
| Invalid requirements, rules and facts during ranking | FR-SEL-10 | `TestRankRejectsInvalidFactsRequirementsAndRules` |
| Weighted scoring and score reasons | FR-SEL-11 | `TestRankFiltersScoresAndTieBreaksByID`, `TestRankRecordsAppliedWeightsAndRuleOrder`, `TestRankAllowsDuplicateRuleNames` |
| Checked score arithmetic | FR-SEL-12 | `TestRankRejectsScoreOverflowAndUnderflow` |
| Filtering and deterministic order | FR-SEL-13, NFR-SEL-01 | `TestRankFiltersScoresAndTieBreaksByID`, `TestRankReturnsEmptyWhenAllCandidatesAreDenied`, `TestRankOrderIsDeterministicAcrossCandidatePermutations`, `FuzzRankDeterministic` |
| Inputs preserved, outputs independent | FR-SEL-14 | `TestRankClonesOutputsAndPreservesInputs` |
| Select winner and no-match | FR-SEL-15 | `TestSelectReturnsTopCandidateOrNoMatch`, `ExampleSelect`, `TestPublicSelectionPipeline` |
| Stable sentinels reachable through context | FR-SEL-16 | `TestValuesExposeStableErrors`, `TestRankRejectsInvalidFactsRequirementsAndRules`, `TestFactsValidation` |
| Ranking includes rejected candidates and returns no partial results on error | FR-SEL-17 | `TestRankWithRejectionsReturnsEveryAdmissionReason`, `TestRankWithRejectionsDiscardsPartialResultsOnError`, `ExampleRankWithRejections` |
| Standard-library-only module, Go floor and hygiene | NFR-SEL-02, NFR-SEL-03 | `TestModuleDeclaresGo125`, `TestReadmeDeclaresGo125`, `TestModuleHasNoRequirementsOrLocalOverrides`, `TestCIVerifiesDependencyBoundary`, `TestCIExercisesEverySupportedGoVersionAndReleaseGate` |

## 8. Source references

None.

## 9. Open questions

- Q1 Should the explanation codes become exported constants? Today they are
  stable, documented strings backed by unexported constants.
