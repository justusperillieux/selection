# AGENTS.md

Rules for anyone, human or agent, changing selection. They are binding. If a
change has to break one, say so in the pull request and, where it is a design
decision, record it in an ADR.

selection is a Go library for deterministic, explainable admission and
weighted selection of caller-supplied candidates, using only the standard
library. Its requirements and design decisions are recorded in
[docs/](docs/README.md).

## Docs first

No behaviour is added or changed before the documents that govern it say so.

- **PRDs** (`docs/prd/NNNN-title.md`, from [the template](docs/prd/TEMPLATE.md))
  state *what* the library does: problem, use cases, goals and non-goals,
  functional requirements `FR-SEL-NN`, non-functional requirements
  `NFR-SEL-NN`, API sketch, acceptance criteria mapped to named tests, open
  questions. This library's area code is `SEL`.
- **ADRs** (`docs/adr/NNNN-title.md`, MADR style, from
  [the template](docs/adr/TEMPLATE.md)) state *how and why*: context, decision
  drivers, considered options with pros and cons, decision, consequences.
- **Lifecycle.** New PRDs and ADRs start as `Proposed` and are reviewed in a
  pull request; merged, they become `Accepted`. Implementation follows
  acceptance — for small changes in the same pull request, as separate
  commits, documents first.
- A decision made while implementing gets a new ADR **in the same pull
  request as the code**. Changing public API, adding a dependency, changing
  an explanation code or the ranking order, or changing error semantics
  always needs one.
- **Accepted ADRs are never edited**, except for their status line. To change
  a decision, add a new ADR with `Supersedes: ADR-NNNN` and set the old one to
  `Superseded by ADR-MMMM`.
- PRDs are kept current: a pull request that changes behaviour updates the
  requirements it touches. Requirement IDs are never reused or renumbered.
- [docs/README.md](docs/README.md) indexes every PRD and ADR with its status;
  update it whenever a document is added or changes status.
- **Traceability.** Tests cite the requirement they verify in a comment
  (`// FR-SEL-03`). Every functional requirement has at least one test.

## Public API

- The public API is every exported identifier. It is documented, covered by
  tests and examples, and changed only through an ADR.
- Implementation details stay unexported (or move under `internal/` if a
  second package ever needs them). Do not export something only to test it;
  test from inside the package instead.
- Operator names (`Operator` values) and explanation codes (`Reason.Code`)
  are stable strings that callers may persist or display; changing one is a
  breaking change.
- Versioning follows semver. While the major version is `0`, a minor release
  may break the API; every break is listed in `CHANGELOG.md` and backed by an
  ADR.

## Layout

- `.` (package `selection`): typed `Value`s and `Facts`, `Requirement`
  evaluation and `Admit`, `Candidate`/`ScoreRule` ranking with `Rank` and
  `Select`, and all sentinel errors.
- `docs/`: PRDs, ADRs and their index.

## Engineering rules

1. **Small, explicit contracts.** Every exported type and function documents
   its behaviour, errors and ownership of inputs and outputs.
2. **Dependencies.** Standard library only. No third-party modules; a new
   dependency needs an ADR, and CI checks the boundary.
3. **Errors.** Sentinel errors are part of the API; wrap with `%w`, keep the
   sentinel reachable through added context, and test with `errors.Is`.
4. **Determinism.** The same input gives the same output: no randomness, no
   map iteration order in results, no dependence on input order beyond the
   documented tie-break.
5. **Pure functions.** The package performs no I/O, keeps no global state
   and does not block; it never mutates caller inputs and never logs.
6. **Concurrency.** Functions are safe for concurrent use as long as callers
   do not mutate the inputs concurrently; tests run with the race detector.

## Testing

- Unit tests for every exported function; examples (`example_test.go`) for
  the public entry points, kept in sync with the README.
- Table-driven tests for operators, validation and explanation codes.
- `FuzzRankDeterministic` guards ranking determinism under input
  permutation; run it briefly before opening a pull request that touches
  ranking.
- `repository_test.go` pins the repository contract (Go floor, CI gates,
  dependency boundary).
- Tests are deterministic and pass with `go test -race -count=3 ./...`.

## Workflow

- Branch from `main`, open a pull request, merge only with green CI. Nothing
  is pushed to `main` directly.
- Commit subjects use conventional-commit prefixes (`feat:`, `fix:`,
  `refactor:`, `docs:`, `test:`, `ci:`, `chore:`; `!` for breaking changes)
  and say what changed; the body says why.
- Before opening a pull request:

  ```sh
  gofmt -l .                     # prints nothing
  go vet ./...
  go test -race -count=1 ./...
  golangci-lint run ./...
  go mod tidy && git diff --exit-code go.mod
  go test -run '^$' -fuzz=FuzzRankDeterministic -fuzztime=5s .
  ```

  This repository is a single module. The optional `.pre-commit-config.yaml`
  runs gofmt, vet and the tests as local hooks.
- CI workflows pin every action to a full commit SHA, use only `push` and
  `pull_request` triggers (never `pull_request_target`) and read-only
  permissions. Dependabot keeps Go modules and actions current.
- Releases are tags `vX.Y.Z` on `main`, with the changelog section as
  release notes.
