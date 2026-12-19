package service

import "errors"

// The HTTP API maps these kinds to status codes, so that clients can tell a
// mistake in the request from a change made by someone else.
var (
	ErrInvalid  = errors.New("invalid input")
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
)

type kindError struct {
	error
	kind error
}

func (e kindError) Unwrap() []error { return []error{e.error, e.kind} }

func invalid(err error) error  { return kindError{err, ErrInvalid} }
func notFound(err error) error { return kindError{err, ErrNotFound} }
func conflict(err error) error { return kindError{err, ErrConflict} }
