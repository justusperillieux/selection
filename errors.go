package selection

import "errors"

// Sentinel errors returned by the package. Returned errors add context such as
// the candidate, rule, key or operand and may match more than one sentinel;
// test for them with errors.Is.
var (
	// ErrInvalidValue reports a Value with an unknown kind, including the zero
	// Value, or a number that is NaN or infinite.
	ErrInvalidValue = errors.New("selection: invalid value")
	// ErrInvalidFacts reports an empty fact key or an invalid fact value; an
	// invalid value also matches ErrInvalidValue.
	ErrInvalidFacts = errors.New("selection: invalid facts")
	// ErrInvalidRequirement reports a malformed Requirement or ScoreRule, or a
	// score that would overflow or underflow int64.
	ErrInvalidRequirement = errors.New("selection: invalid requirement")
	// ErrDuplicateCandidate reports a candidate with an empty ID or an ID that
	// appears more than once.
	ErrDuplicateCandidate = errors.New("selection: duplicate candidate")
	// ErrNoMatch is returned by Select when no candidate is admitted.
	ErrNoMatch = errors.New("selection: no match")
)
