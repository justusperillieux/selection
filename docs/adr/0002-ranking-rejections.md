# ADR 0002: Reasons for rejected candidates

| Field | Value |
|---|---|
| Status | Accepted |
| Date | 2026-12-11 |
| Deciders | Justus Perillieux |
| Supersedes | — |
| Related | FR-SEL-08, FR-SEL-13, FR-SEL-17 |

## Context

Ranking reports the scoring and admission reasons for eligible candidates.
Callers displaying a decision also need the admission reasons for candidates
that failed a requirement.

## Considered options

- Have callers rerun admission for every absent candidate. This duplicates
  validation and matching work.
- Add a ranking function that also returns the rejected candidates and their
  admission reasons from the same pass.

## Decision

Add RankWithRejections. It shares Rank's validation, admission and scoring
pass. It returns rejected candidate IDs in ascending order, with all of each
candidate's admission reasons in requirement order. Do not score rejected
candidates. On error return neither list.

Rank and Select continue to return only admitted candidates.

## Consequences

Callers can render a complete admission decision with one evaluation. A
rejection contains the candidate ID and reasons, so callers can correlate it
with their original inputs without a second copy of the facts or payload.
