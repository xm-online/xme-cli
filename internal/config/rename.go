package config

import (
	"os"
	"time"
)

// Rename retry budget for replacing the profile file while another process has it open.
const (
	renameAttempts = 20
	renameWait     = 5 * time.Millisecond
)

// replaceFile atomically renames tmp over dst. On Windows a rename over a file that another
// reader holds open fails with a sharing or access error; it is retried briefly.
func replaceFile(tmp, dst string) error {
	return retryRename(os.Rename, renameRetryable, renameAttempts, renameWait, tmp, dst)
}

// retryRename calls rename up to attempts times while the error is retryable.
func retryRename(rename func(oldpath, newpath string) error, retryable func(error) bool,
	attempts int, wait time.Duration, oldpath, newpath string,
) error {
	var err error
	for i := range attempts {
		if err = rename(oldpath, newpath); err == nil || !retryable(err) {
			return err
		}
		if i < attempts-1 {
			time.Sleep(wait * time.Duration(i+1))
		}
	}
	return err
}
