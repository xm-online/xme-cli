//go:build !windows

package config

// renameRetryable is false: POSIX rename replaces an open file without error.
func renameRetryable(error) bool { return false }
