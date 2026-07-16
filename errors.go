package selection

import "errors"

var (
	ErrInvalidValue       = errors.New("selection: invalid value")
	ErrInvalidFacts       = errors.New("selection: invalid facts")
	ErrInvalidRequirement = errors.New("selection: invalid requirement")
	ErrDuplicateCandidate = errors.New("selection: duplicate candidate")
	ErrNoMatch            = errors.New("selection: no match")
)
