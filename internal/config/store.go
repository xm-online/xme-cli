package config

import (
	"fmt"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// ProfileStore is the use-case layer over the profile file in dir.
type ProfileStore struct {
	dir    string
	onLoad func(*File)
	now    func() time.Time
}

// NewProfileStore returns a store for the profile file in dir.
func NewProfileStore(dir string) *ProfileStore {
	return &ProfileStore{dir: dir}
}

// OnLoad registers a hook that sees every file the store loads (no second read). It returns s.
func (s *ProfileStore) OnLoad(fn func(*File)) *ProfileStore {
	s.onLoad = fn
	return s
}

// WithClock sets the clock that stamps create_date; nil or unset means time.Now. It returns s.
func (s *ProfileStore) WithClock(now func() time.Time) *ProfileStore {
	s.now = now
	return s
}

func (s *ProfileStore) clock() time.Time {
	if s.now == nil {
		return time.Now()
	}
	return s.now()
}

func (s *ProfileStore) load() (*File, error) {
	f, err := Load(s.dir)
	if err == nil && s.onLoad != nil {
		s.onLoad(f)
	}
	return f, err
}

// AddResult describes a saved profile.
type AddResult struct {
	Profile       Profile
	BecameCurrent bool
	Upgraded      bool
	Insecure      bool
}

// ListResult is every profile in insertion order plus the current profile name ("" if none).
type ListResult struct {
	Current  string
	Profiles []Profile
}

// GetResult is one profile and whether it is current.
type GetResult struct {
	Profile Profile
	Current bool
}

// SetCurrentResult is the profile made current and whether the file was upgraded.
type SetCurrentResult struct {
	Profile  Profile
	Upgraded bool
}

// RemoveResult describes a removal, or with DryRun what would be removed.
type RemoveResult struct {
	Profile           Profile
	WasCurrent        bool
	CredentialsStored bool
	DryRun            bool
	Upgraded          bool
}

func (f *File) index(name string) int {
	for i, p := range f.Profiles {
		if SameName(p.Name, name) {
			return i
		}
	}
	return -1
}

func notFound(name string, f *File) *Error {
	msg := fmt.Sprintf("profile %q not found", name)
	if len(f.Profiles) == 0 {
		msg += "; no profiles exist"
	} else {
		names := make([]string, len(f.Profiles))
		for i, p := range f.Profiles {
			names[i] = p.Name
		}
		msg += "; existing profiles: " + strings.Join(names, ", ")
	}
	return &Error{Kind: KindNotFound, Reason: ReasonNotFound, Msg: msg}
}

// checkAdd runs every check that does not need the key: name, address, duplicate, file readable.
func (s *ProfileStore) checkAdd(name, rawURL string) (f *File, addr string, insecure bool, err error) {
	if err := ValidateName(name); err != nil {
		return nil, "", false, err
	}
	addr, insecure, err = NormalizeAddress(rawURL)
	if err != nil {
		return nil, "", false, err
	}
	f, err = s.load()
	if err != nil {
		return nil, "", false, err
	}
	if i := f.index(name); i >= 0 {
		return nil, "", false, &Error{
			Kind:   KindConflict,
			Reason: ReasonNameTaken,
			Msg: fmt.Sprintf("profile %q already exists as %q; profile names are unique regardless of letter case",
				name, f.Profiles[i].Name),
		}
	}
	return f, addr, insecure, nil
}

// CheckAdd runs the checks Add would run, without writing, so a key is never asked for an add
// that cannot succeed.
func (s *ProfileStore) CheckAdd(name, rawURL string) error {
	_, _, _, err := s.checkAdd(name, rawURL)
	return err
}

// Add validates and saves a new profile; the first profile becomes current. The entry gets
// create_date from the store clock (RFC 3339 UTC) and api_key only when key is not empty.
func (s *ProfileStore) Add(name, rawURL, key string) (AddResult, error) {
	f, addr, insecure, err := s.checkAdd(name, rawURL)
	if err != nil {
		return AddResult{}, err
	}
	p := Profile{
		Name:    name,
		BaseURL: addr,
		// !!timestamp keeps the date unquoted, as a person would write it.
		CreateDate: yaml.Node{Kind: yaml.ScalarNode, Tag: "!!timestamp", Value: s.clock().UTC().Format(time.RFC3339)},
	}
	if key != "" {
		p.APIKey = yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}
	}
	f.Profiles = append(f.Profiles, p)
	became := f.Current == ""
	if became {
		f.Current = name
	}
	upgraded, err := Save(s.dir, f)
	if err != nil {
		return AddResult{}, err
	}
	return AddResult{Profile: p, BecameCurrent: became, Upgraded: upgraded, Insecure: insecure}, nil
}

// List returns all profiles and the current name.
func (s *ProfileStore) List() (ListResult, error) {
	f, err := s.load()
	if err != nil {
		return ListResult{}, err
	}
	return ListResult{Current: f.Current, Profiles: f.Profiles}, nil
}

// Get returns one profile by name, ignoring letter case.
func (s *ProfileStore) Get(name string) (GetResult, error) {
	f, err := s.load()
	if err != nil {
		return GetResult{}, err
	}
	i := f.index(name)
	if i < 0 {
		return GetResult{}, notFound(name, f)
	}
	p := f.Profiles[i]
	return GetResult{Profile: p, Current: SameName(f.Current, p.Name)}, nil
}

// SetCurrent makes the named profile current, storing its name as saved.
func (s *ProfileStore) SetCurrent(name string) (SetCurrentResult, error) {
	f, err := s.load()
	if err != nil {
		return SetCurrentResult{}, err
	}
	i := f.index(name)
	if i < 0 {
		return SetCurrentResult{}, notFound(name, f)
	}
	f.Current = f.Profiles[i].Name
	upgraded, err := Save(s.dir, f)
	if err != nil {
		return SetCurrentResult{}, err
	}
	return SetCurrentResult{Profile: f.Profiles[i], Upgraded: upgraded}, nil
}

// Remove deletes a profile; its key is part of the entry and goes in the same write.
// With dryRun it only reports the profile and whether a stored key would be removed.
func (s *ProfileStore) Remove(name string, dryRun bool) (RemoveResult, error) {
	f, err := s.load()
	if err != nil {
		return RemoveResult{}, err
	}
	i := f.index(name)
	if i < 0 {
		return RemoveResult{}, notFound(name, f)
	}
	p := f.Profiles[i]
	res := RemoveResult{Profile: p, WasCurrent: SameName(f.Current, p.Name), DryRun: dryRun}
	if dryRun {
		_, state := p.Key()
		res.CredentialsStored = state == KeyStored || state == KeyInvalid
		return res, nil
	}
	f.Profiles = append(f.Profiles[:i:i], f.Profiles[i+1:]...)
	if res.WasCurrent {
		f.Current = ""
	}
	upgraded, err := Save(s.dir, f)
	if err != nil {
		return RemoveResult{}, err
	}
	res.Upgraded = upgraded
	return res, nil
}
