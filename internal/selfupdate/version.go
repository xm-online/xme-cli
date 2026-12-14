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

// IsDev reports whether v is a development build (see tools/version): not a valid version, any
// build metadata (+sha, +dirty; releases never carry it) or a "dev" pre-release identifier
// (0.0.0-dev, 1.0.1-dev.3, 1.0.0-rc.1.dev.3).
func IsDev(v string) bool {
	s, err := Normalize(v)
	if err != nil {
		return true
	}
	if semver.Build("v"+s) != "" {
		return true
	}
	for _, id := range strings.Split(strings.TrimPrefix(semver.Prerelease("v"+s), "-"), ".") {
		if id == "dev" {
			return true
		}
	}
	return false
}

// Compare orders two normalized versions (without "v") by semver precedence.
func Compare(a, b string) int {
	return semver.Compare("v"+a, "v"+b)
}
