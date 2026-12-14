package selfupdate

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/mod/semver"
)

// fullSemver is MAJOR.MINOR.PATCH with optional pre-release and build; semver.IsValid alone also
// accepts shorthands such as v1.2.
var fullSemver = regexp.MustCompile(`^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$`)

// Normalize returns v without a leading "v", or an error when v is not a full semver version.
func Normalize(v string) (string, error) {
	s := strings.TrimPrefix(v, "v")
	if !fullSemver.MatchString(s) || !semver.IsValid("v"+s) {
		return "", fmt.Errorf("invalid version %q: want MAJOR.MINOR.PATCH, e.g. 1.2.3", v)
	}
	return s, nil
}

// IsDev reports whether v is a development build: not a valid version, or a "-dev" pre-release.
func IsDev(v string) bool {
	s, err := Normalize(v)
	if err != nil {
		return true
	}
	return strings.HasPrefix(semver.Prerelease("v"+s), "-dev")
}

// Compare orders two normalized versions (without "v") by semver precedence.
func Compare(a, b string) int {
	return semver.Compare("v"+a, "v"+b)
}
