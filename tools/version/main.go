// Command version prints the xme build version as semver, derived from git tags (vX.Y.Z):
//
//	on tag v1.0.0           1.0.0
//	3 commits after v1.0.0  1.0.1-dev.3+abc1234
//	no tag                  0.0.0-dev+abc1234
//	uncommitted changes     ".dirty" in build metadata (1.0.0+dirty)
//
// Usage: go run ./tools/version (used by the Makefile).
package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// describeRe splits `git describe --long --dirty` output: tag, commits since tag, hash, dirty.
var describeRe = regexp.MustCompile(`^(.+)-(\d+)-g([0-9a-f]+)(-dirty)?$`)

// semverTagRe is a vX.Y.Z tag with an optional pre-release (semver 2.0 numeric rules).
var semverTagRe = regexp.MustCompile(`^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)

func main() {
	v, err := current()
	if err != nil {
		fmt.Fprintln(os.Stderr, "version:", err)
		os.Exit(1)
	}
	fmt.Println(v)
}

func current() (string, error) {
	desc, err := git("describe", "--tags", "--long", "--dirty", "--match", "v[0-9]*.[0-9]*.[0-9]*")
	if err == nil {
		return format(desc, "", false)
	}
	hash, err := git("rev-parse", "--short", "HEAD")
	if err != nil {
		return "", err
	}
	status, err := git("status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return "", err
	}
	return format("", hash, status != "")
}

func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// format turns `git describe --long --dirty` output into semver. With describe empty (no tag)
// it uses hash and dirty instead.
func format(describe, hash string, dirty bool) (string, error) {
	if describe == "" {
		return "0.0.0-dev+" + hash + dirtySuffix(dirty, "."), nil
	}
	m := describeRe.FindStringSubmatch(describe)
	if m == nil {
		return "", fmt.Errorf("unrecognised git describe output %q", describe)
	}
	tag, commits, hash, dirty := m[1], m[2], m[3], m[4] != ""
	t := semverTagRe.FindStringSubmatch(tag)
	if t == nil {
		return "", fmt.Errorf("tag %q is not vMAJOR.MINOR.PATCH[-PRERELEASE]", tag)
	}
	major, minor, patch, pre := t[1], t[2], t[3], t[4]
	if commits == "0" {
		v := major + "." + minor + "." + patch
		if pre != "" {
			v += "-" + pre
		}
		return v + dirtySuffix(dirty, "+"), nil
	}
	meta := "+" + hash + dirtySuffix(dirty, ".")
	if pre != "" {
		return fmt.Sprintf("%s.%s.%s-%s.dev.%s%s", major, minor, patch, pre, commits, meta), nil
	}
	p, err := strconv.Atoi(patch)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s.%s.%d-dev.%s%s", major, minor, p+1, commits, meta), nil
}

func dirtySuffix(dirty bool, sep string) string {
	if dirty {
		return sep + "dirty"
	}
	return ""
}
