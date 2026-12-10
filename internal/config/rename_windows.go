//go:build windows

package config

import (
	"errors"
	"syscall"
)

// errorSharingViolation is ERROR_SHARING_VIOLATION (winerror.h).
const errorSharingViolation syscall.Errno = 32

// renameRetryable reports the transient errors Windows returns when the target is open elsewhere.
func renameRetryable(err error) bool {
	return errors.Is(err, syscall.ERROR_ACCESS_DENIED) || errors.Is(err, errorSharingViolation)
}
