package selfupdate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrPermission means the binary or its directory cannot be written by the current user.
var ErrPermission = errors.New("permission denied")

// Replace atomically replaces the file exe points to (symlinks resolved) with bin, mode 0755, and
// returns the resolved path. The new binary is written to a temp file in the same directory and
// renamed over the old one, so a failure leaves the old binary and no temp file behind.
func Replace(exe string, bin []byte) (string, error) {
	target, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", exe, err)
	}
	if err := writeAndRename(target, bin); err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return target, fmt.Errorf("cannot replace %s: %w", target, ErrPermission)
		}
		return target, fmt.Errorf("cannot replace %s: %w", target, err)
	}
	return target, nil
}

func writeAndRename(target string, bin []byte) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(target), ".xme-update-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(bin); err != nil {
		return err
	}
	if err = tmp.Chmod(0o755); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}
