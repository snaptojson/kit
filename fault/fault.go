// Package fault is the error vocabulary the services share: the sentinels a failure is
// compared against, and the shape a handler turns into a response.
//
// The vocabulary is deliberately small. A sentinel here means the same thing in every
// service, which is what lets `errors.Is` decide the status in one place. A failure that
// only one service can produce stays in that service.
package fault

import (
	"errors"
	"strings"
)

var (
	// ErrNotFound is a row that does not exist, or one belonging to another tenant.
	ErrNotFound = errors.New("not found")
	// ErrInvalid marks caller input that failed validation.
	ErrInvalid = errors.New("invalid input")
	// ErrUnauthorized covers every authentication failure.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrForbidden is a caller that proved who it is and may still not reach what it asked for.
	ErrForbidden = errors.New("forbidden")
	// ErrConflict is a write the database refused because the row is already there, or a guard
	// that matched no row because another writer moved it first.
	ErrConflict = errors.New("conflict")
	// ErrUnreachable is a call this service made outbound that did not land.
	ErrUnreachable = errors.New("unreachable")
)

// Error is one HTTP outcome: the status, the machine-readable code, the sentence a caller
// reads, and the cause kept for the log line.
type Error struct {
	Status  int
	Code    string
	Message string
	// Canonical is set on a signature failure: the string the caller should have signed.
	Canonical string
	// Cause is what the handler saw. It reaches the log, never the response.
	Cause error
}

// NewError builds an error with an explicit status and code.
func NewError(status int, code, message string) Error {
	return Error{Status: status, Code: code, Message: message}
}

// Reason strips every sentinel prefix a service wrapped around the caller's own sentence,
// so the response reads "amount must be positive" instead of "invalid input: amount must be
// positive".
func Reason(err error, sentinels ...error) string {
	message := err.Error()
	for _, sentinel := range sentinels {
		message = strings.TrimPrefix(message, sentinel.Error()+": ")
	}
	return message
}
