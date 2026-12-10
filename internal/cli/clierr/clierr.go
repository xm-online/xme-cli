// Package clierr defines the typed errors commands return and their exit codes.
package clierr

import (
	"errors"
	"fmt"
)

// Exit codes shared by every command (see docs/architecture-map.md, Error handling).
const (
	CodeOK       = 0
	CodeGeneral  = 1
	CodeUsage    = 2
	CodeAuth     = 3
	CodeNotFound = 4
	CodeConflict = 5
)

// Error carries an exit code and a machine-readable kind alongside the wrapped cause.
type Error struct {
	Code int
	Kind string
	Err  error
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

func newErr(code int, kind, format string, args ...any) error {
	return &Error{Code: code, Kind: kind, Err: fmt.Errorf(format, args...)}
}

// Usage reports invalid or missing input (exit 2).
func Usage(format string, args ...any) error { return newErr(CodeUsage, "usage", format, args...) }

// Auth reports a missing, invalid or expired credential (exit 3).
func Auth(format string, args ...any) error { return newErr(CodeAuth, "auth", format, args...) }

// NotFound reports a missing resource (exit 4).
func NotFound(format string, args ...any) error {
	return newErr(CodeNotFound, "not_found", format, args...)
}

// Conflict reports a conflict or failed precondition (exit 5).
func Conflict(format string, args ...any) error {
	return newErr(CodeConflict, "conflict", format, args...)
}

// ExitCode maps an error to the process exit code: nil → 0, typed → its code, other → 1.
func ExitCode(err error) int {
	if err == nil {
		return CodeOK
	}
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return CodeGeneral
}

// Kind returns the machine-readable kind of err ("error" for untyped errors).
func Kind(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Kind
	}
	return "error"
}
