package config

import (
	"fmt"
	"strings"
)

// ProfileStore is the use-case layer over the profile file in dir.
type ProfileStore struct {
	dir   string
	creds CredentialStore
}

// NewProfileStore returns a store for the profile file in dir. A nil creds holds no credentials.
func NewProfileStore(dir string, creds CredentialStore) *ProfileStore {
	if creds == nil {
		creds = NoopCredentialStore{}
	}
	return &ProfileStore{dir: dir, creds: creds}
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

func identityOf(p Profile) Identity {
	return Identity{Kind: IdentitySaved, Name: p.Name, Address: p.BaseURL}
}

// Add validates and saves a new profile; the first profile becomes current.
func (s *ProfileStore) Add(name, rawURL string) (AddResult, error) {
	if err := ValidateName(name); err != nil {
		return AddResult{}, err
	}
	addr, insecure, err := NormalizeAddress(rawURL)
	if err != nil {
		return AddResult{}, err
	}
	f, err := Load(s.dir)
	if err != nil {
		return AddResult{}, err
	}
	if i := f.index(name); i >= 0 {
		return AddResult{}, &Error{
			Kind:   KindConflict,
			Reason: ReasonNameTaken,
			Msg: fmt.Sprintf("profile %q already exists as %q; profile names are unique regardless of letter case",
				name, f.Profiles[i].Name),
		}
	}
	p := Profile{Name: name, BaseURL: addr}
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
	f, err := Load(s.dir)
	if err != nil {
		return ListResult{}, err
	}
	return ListResult{Current: f.Current, Profiles: f.Profiles}, nil
}

// Get returns one profile by name, ignoring letter case.
func (s *ProfileStore) Get(name string) (GetResult, error) {
	f, err := Load(s.dir)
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
	f, err := Load(s.dir)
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

// Remove deletes a profile and discards its credentials. With dryRun it only reports
// the profile and whether credentials exist. If the discard fails after the profile
// was removed, the result is still returned together with a credentials_not_discarded error.
func (s *ProfileStore) Remove(name string, dryRun bool) (RemoveResult, error) {
	f, err := Load(s.dir)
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
		has, err := s.creds.Has(identityOf(p))
		if err != nil {
			return RemoveResult{}, fmt.Errorf("check stored credentials for profile %q: %w", p.Name, err)
		}
		res.CredentialsStored = has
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
	if err := s.creds.Discard(identityOf(p)); err != nil {
		return res, &Error{
			Kind:   KindGeneral,
			Reason: ReasonCredentialsNotDiscarded,
			Msg: fmt.Sprintf("profile %q was removed but its stored credentials could not be discarded and were left behind: %v",
				p.Name, err),
			Err: err,
		}
	}
	return res, nil
}
