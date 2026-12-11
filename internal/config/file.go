package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// FormatVersion is the profile file format written by this CLI.
const FormatVersion = 1

const fileName = "config.yaml"

// Profile is one saved environment. Unknown keys are kept so a newer optional field
// survives a rewrite by an older CLI.
type Profile struct {
	Name    string `yaml:"name"`
	BaseURL string `yaml:"base_url"`
	// APIKey and CreateDate stay raw nodes so a non-string value never fails the load and
	// every value is written back unchanged; Key and CreatedAt interpret them.
	APIKey     yaml.Node            `yaml:"api_key,omitempty"`
	CreateDate yaml.Node            `yaml:"create_date,omitempty"`
	Extra      map[string]yaml.Node `yaml:",inline"`
}

// Key returns the stored API key and its state: an absent, null or blank value is none, a
// string that follows the key rules is stored, anything else (including a non-string) is invalid.
func (p Profile) Key() (string, KeyState) {
	n := p.APIKey
	if n.IsZero() {
		return "", KeyNone
	}
	if n.Kind != yaml.ScalarNode {
		return "", KeyInvalid
	}
	switch n.Tag {
	case "!!null":
		return "", KeyNone
	case "!!str":
		return StoredKey(n.Value)
	}
	return "", KeyInvalid
}

// minNonTextKeyLen is the shortest non-string api_key value (a number or boolean) treated
// as a key to redact: shorter values such as 1 or true cannot leak a key under the key-leak
// NFR (6+ characters) and would mask unrelated text (review-2026-12-11-3 S5).
const minNonTextKeyLen = 6

// RawKeys returns every api_key scalar of the file as written and trimmed, valid or not, so a
// redactor can remove them from any message. A null value (state none) and a non-string value
// shorter than minNonTextKeyLen are skipped. It never fails and returns nothing for a nil file.
func (f *File) RawKeys() []string {
	if f == nil {
		return nil
	}
	var out []string
	for _, p := range f.Profiles {
		n := p.APIKey
		if n.Kind != yaml.ScalarNode || n.Value == "" || n.Tag == "!!null" {
			continue
		}
		if n.Tag != "!!str" && len(strings.TrimSpace(n.Value)) < minNonTextKeyLen {
			continue
		}
		out = append(out, n.Value)
		if t := strings.TrimSpace(n.Value); t != n.Value {
			out = append(out, t)
		}
	}
	return out
}

// CreatedAt returns when the profile was added. A missing or unparsable date reports false.
func (p Profile) CreatedAt() (time.Time, bool) {
	n := p.CreateDate
	if n.Kind != yaml.ScalarNode || (n.Tag != "!!str" && n.Tag != "!!timestamp") {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, n.Value)
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

var parserLine = regexp.MustCompile(`line (\d+)`)

// parseLine extracts the line number from a YAML parser error, 0 when it names none. Only the
// number is used; the parser's text can quote part of a value.
func parseLine(err error) int {
	m := parserLine.FindStringSubmatch(err.Error())
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// syntaxProblem describes a parse failure by line only, never by the parser's text.
func syntaxProblem(err error) string {
	if n := parseLine(err); n > 0 {
		return fmt.Sprintf("invalid YAML at line %d", n)
	}
	return "invalid YAML at an unknown line"
}

// File is the versioned profile file (<dir>/config.yaml).
type File struct {
	Version  int                  `yaml:"version"`
	Current  string               `yaml:"current,omitempty"`
	Profiles []Profile            `yaml:"profiles,omitempty"`
	Extra    map[string]yaml.Node `yaml:",inline"`

	// older is set by Load when the file was in an older format; Save reports the upgrade.
	older bool
}

// Path returns the profile file location inside dir.
func Path(dir string) string { return filepath.Join(dir, fileName) }

// homeUnknown explains an empty profile folder: the caller could not find the home folder.
const homeUnknown = "the home folder is unknown, so the profile folder ~/.xme-cli cannot be located; set HOME (USERPROFILE on Windows) or target an address with --base-url"

func fileErr(reason, format string, args ...any) *Error {
	return &Error{Kind: KindGeneral, Reason: reason, Msg: fmt.Sprintf(format, args...)}
}

// Load reads the profile file in dir. An absent folder or file yields an empty File.
// It never modifies the file; unreadable, malformed or newer-format files are refused.
func Load(dir string) (*File, error) {
	if dir == "" {
		return nil, fileErr(ReasonFileUnreadable, "cannot read profile file: %s", homeUnknown)
	}
	sweepStaleTemps(dir)
	path := Path(dir)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &File{Version: FormatVersion}, nil
	}
	if err != nil {
		e := fileErr(ReasonFileUnreadable, "cannot read profile file %s: %v", path, err)
		e.Err = err
		return nil, e
	}
	malformed := func(why string, cause error) error {
		e := fileErr(ReasonFileMalformed, "profile file %s is malformed: %s", path, why)
		e.Err = cause
		return e
	}
	var probe struct {
		Version *int `yaml:"version"`
	}
	if err := yaml.Unmarshal(data, &probe); err != nil {
		return nil, malformed(syntaxProblem(err), err)
	}
	if probe.Version == nil {
		return nil, malformed("missing version", nil)
	}
	if *probe.Version > FormatVersion {
		return nil, fileErr(ReasonFileVersionUnsupported,
			"profile file %s uses format version %d, newer than supported version %d; upgrade xme",
			path, *probe.Version, FormatVersion)
	}
	var f File
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, malformed(syntaxProblem(err), err)
	}
	for i, p := range f.Profiles {
		if err := ValidateName(p.Name); err != nil {
			return nil, malformed(err.Error(), err)
		}
		// Hand edits are normalized in memory only; the file is rewritten on the next CLI change.
		addr, _, why := normalizeAddress(p.BaseURL)
		if why != "" {
			return nil, malformed(fmt.Sprintf("profile %q has an invalid base_url: %s; expected %s", p.Name, why, addressForm), nil)
		}
		f.Profiles[i].BaseURL = addr
		for _, q := range f.Profiles[:i] {
			if SameName(p.Name, q.Name) {
				return nil, malformed(fmt.Sprintf("profile names %q and %q differ only in letter case", q.Name, p.Name), nil)
			}
		}
	}
	f.older = f.Version < FormatVersion
	return &f, nil
}

// Save writes f to dir atomically in the current format (temp file, fsync, rename).
// upgraded reports that the file on disk was in an older format.
func Save(dir string, f *File) (upgraded bool, err error) {
	if dir == "" {
		return false, fileErr(ReasonFileWriteFailed, "cannot write profile file: %s", homeUnknown)
	}
	fail := func(cause error) (bool, error) {
		e := fileErr(ReasonFileWriteFailed, "cannot write profile file %s: %v", Path(dir), cause)
		e.Err = cause
		return false, e
	}
	out := *f
	out.Version = FormatVersion
	data, err := yaml.Marshal(&out)
	if err != nil {
		return fail(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fail(err)
	}
	tightenDir(dir)
	sweepStaleTemps(dir)
	tmp, err := os.CreateTemp(dir, tempPattern)
	if err != nil {
		return fail(err)
	}
	tmpName := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		return fail(err)
	}
	if _, err := tmp.Write(data); err != nil {
		return fail(err)
	}
	if err := tmp.Sync(); err != nil {
		return fail(err)
	}
	if err := tmp.Close(); err != nil {
		return fail(err)
	}
	if err := replaceFile(tmpName, Path(dir)); err != nil {
		return fail(err)
	}
	committed = true
	return f.older, nil
}

// tempPattern names the temp file of an atomic save.
const tempPattern = ".config-*.tmp"

// staleTempAge is how old a temp save file must be before it counts as left by a killed
// save. A live save holds its temp file for milliseconds, so a concurrent writer's file is
// never removed (login spec §6 File protection; review-2026-12-11-3 S1).
const staleTempAge = 10 * time.Second

// sweepStaleTemps removes temp save files a killed save left behind; they may hold keys.
// Best effort: errors are ignored so a read never fails on cleanup.
func sweepStaleTemps(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if ok, _ := filepath.Match(tempPattern, e.Name()); !ok {
			continue
		}
		m := filepath.Join(dir, e.Name())
		fi, err := os.Lstat(m)
		if err != nil || !fi.Mode().IsRegular() || time.Since(fi.ModTime()) < staleTempAge {
			continue
		}
		_ = os.Remove(m)
	}
}

// Housekeep tightens an existing profile folder to owner-only and sweeps stale temp save
// files. Best effort and silent; it never creates the folder.
func Housekeep(dir string) {
	if dir == "" {
		return
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return
	}
	tightenDir(dir)
	sweepStaleTemps(dir)
}

// tightenDir drops group and other permission bits from an existing profile folder, so a
// folder created before xme stays owner-only (login spec §6; review-2026-12-11-3 S7). Owner
// bits are kept as they are. Best effort; a no-op on Windows.
func tightenDir(dir string) {
	if runtime.GOOS == "windows" {
		return
	}
	fi, err := os.Stat(dir)
	if err != nil || fi.Mode().Perm()&0o077 == 0 {
		return
	}
	_ = os.Chmod(dir, fi.Mode().Perm()&0o700)
}
