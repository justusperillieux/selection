# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
While the major version is `0`, a minor release may break the API.

## [Unreleased]

## [0.2.1] - 2026-12-11

### Fixed

- The installation example now selects a release that includes
  `RankWithRejections`.

## [0.2.0] - 2026-12-11

### Added

- `RankWithRejections` reports admission reasons for rejected candidates.

## [0.1.0] - 2026-12-11

First public release.

### Added

- Typed fact values: `String`, `Number`, `Boolean` and `Strings`
  constructors with kind-checked accessors, `Value.Validate` (finite numbers,
  known kinds) and defensive copying of string lists.
- `Facts`, a map of named values with deterministic `Validate` (sorted key
  order) and a deep `Clone`.
- `Requirement` with the operators `Exists`, `Equal`, `NotEqual`, `In`,
  `NotIn`, `GreaterOrEqual`, `LessOrEqual` and `Contains`, operand
  validation, and `Evaluate`, which explains each result with a `Reason`
  code: `matched`, `not_matched`, `missing_fact` or `kind_mismatch`.
- `Admit`, which evaluates every requirement for one set of facts and
  returns all reasons in requirement order.
- Generic `Candidate[T]` ranking: `Rank` admits candidates, scores them with
  weighted `ScoreRule`s (positive, zero or negative weights, checked for
  overflow) and orders them by descending score, then ascending ID; `Select`
  returns the winner or `ErrNoMatch`.
- Explanations on every `Ranked[T]` result: admission reasons and one
  `ScoreReason` per rule with the applied weight.
- Sentinel errors for `errors.Is`: `ErrInvalidValue`, `ErrInvalidFacts`,
  `ErrInvalidRequirement`, `ErrDuplicateCandidate` and `ErrNoMatch`.
- Requirements and architecture decision records under `docs/`.

Uses only the standard library. Requires Go 1.25 or newer.

[Unreleased]: https://github.com/justusperillieux/selection/compare/v0.2.1...HEAD
[0.2.1]: https://github.com/justusperillieux/selection/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/justusperillieux/selection/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/justusperillieux/selection/releases/tag/v0.1.0
