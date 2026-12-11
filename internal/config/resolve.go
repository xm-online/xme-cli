package config

import (
	"errors"
	"fmt"
)

// Source names the rank that selected the environment.
type Source string

// The ranked sources, highest first.
const (
	SourceProfileFlag    Source = "profile_flag"
	SourceAddressFlag    Source = "address_flag"
	SourceAddressEnv     Source = "address_env"
	SourceProfileEnv     Source = "profile_env"
	SourceCurrentProfile Source = "current_profile"
)

// Label is the human-facing name of the source, as users type it.
func (s Source) Label() string {
	switch s {
	case SourceProfileFlag:
		return "--profile"
	case SourceAddressFlag:
		return "--base-url"
	case SourceAddressEnv:
		return "XME_BASE_URL"
	case SourceProfileEnv:
		return "XME_PROFILE"
	case SourceCurrentProfile:
		return "the current profile"
	}
	return string(s)
}

// Sources holds the raw selector inputs; an empty value is unset.
type Sources struct {
	ProfileFlag string
	BaseURLFlag string
	APIKeyFlag  string
	BaseURLEnv  string
	ProfileEnv  string
	APIKeyEnv   string
}

// HighestActive returns the highest-ranked explicitly set selector
// (the current profile is not an explicit selector).
func (s Sources) HighestActive() (Source, bool) {
	switch {
	case s.ProfileFlag != "":
		return SourceProfileFlag, true
	case s.BaseURLFlag != "":
		return SourceAddressFlag, true
	case s.BaseURLEnv != "":
		return SourceAddressEnv, true
	case s.ProfileEnv != "":
		return SourceProfileEnv, true
	}
	return "", false
}

// KeySource names where the chosen API key came from.
type KeySource string

// The key sources.
const (
	KeySourceFlag   KeySource = "flag"
	KeySourceStored KeySource = "stored"
	KeySourceEnv    KeySource = "env"
	KeySourceNone   KeySource = "none"
)

// Environment is the resolved target. APIKey is the chosen key, empty when none is presented.
type Environment struct {
	Identity  Identity
	Source    Source
	APIKey    string `json:"-" yaml:"-"`
	KeySource KeySource
	// KeyState is the stored-key state of a saved winner; none for ad-hoc targets.
	KeyState KeyState
}

// String never includes the API key.
func (e Environment) String() string {
	return fmt.Sprintf("%s %s (%s)", e.Identity.Kind, e.Identity.Address, e.Source)
}

// GoString keeps %#v from printing the API key.
func (e Environment) GoString() string { return e.String() }

// Format keeps every fmt verb from printing the API key.
func (e Environment) Format(f fmt.State, _ rune) { _, _ = fmt.Fprint(f, e.String()) }

// Loader opens the profile file; called only when a saved source wins.
type Loader func() (*File, error)

// Resolver picks the environment lazily.
type Resolver struct {
	sources Sources
	load    Loader
}

// NewResolver builds a resolver; nothing is read until Resolve is called.
func NewResolver(s Sources, load Loader) *Resolver { return &Resolver{sources: s, load: load} }

func usageErr(reason, format string, args ...any) *Error {
	return &Error{Kind: KindUsage, Reason: reason, Msg: fmt.Sprintf(format, args...)}
}

const keyOptions = "pass it with --api-key (visible in process lists) or the XME_API_KEY environment variable"

// Resolve walks ranks 1-5; only the winning source is checked.
func (r *Resolver) Resolve() (Environment, error) {
	s := r.sources
	src, ok := s.HighestActive()
	switch {
	case !ok:
		return r.saved(SourceCurrentProfile, "")
	case src == SourceAddressFlag:
		return r.adHoc(src, s.BaseURLFlag)
	case src == SourceAddressEnv:
		return r.adHoc(src, s.BaseURLEnv)
	case src == SourceProfileFlag:
		return r.saved(src, s.ProfileFlag)
	default:
		return r.saved(src, s.ProfileEnv)
	}
}

func (r *Resolver) adHoc(src Source, raw string) (Environment, error) {
	addr, _, err := NormalizeAddress(raw)
	if err != nil {
		var ce *Error
		msg := err.Error()
		if errors.As(err, &ce) {
			msg = ce.Msg
		}
		return Environment{}, &Error{Kind: KindUsage, Reason: ReasonEnvInvalidAddress, Err: err,
			Msg: fmt.Sprintf("address from %s is invalid: %s", src.Label(), msg)}
	}
	key, ks := r.sources.APIKeyFlag, KeySourceFlag
	if key == "" {
		key, ks = r.sources.APIKeyEnv, KeySourceEnv
	}
	if key == "" {
		return Environment{}, usageErr(ReasonEnvAPIKeyMissing,
			"address %s from %s needs an API key: %s", addr, src.Label(), keyOptions)
	}
	return Environment{
		Identity:  Identity{Kind: IdentityAdHoc, Address: addr},
		Source:    src,
		APIKey:    key,
		KeySource: ks,
		KeyState:  KeyNone,
	}, nil
}

func (r *Resolver) saved(src Source, name string) (Environment, error) {
	f, err := r.load()
	if err != nil {
		return Environment{}, err
	}
	if src == SourceCurrentProfile {
		if f.Current == "" {
			return Environment{}, usageErr(ReasonEnvNotSelected,
				"no environment selected: pass --profile <name>, --base-url <address> with an API key, set XME_PROFILE or XME_BASE_URL, or run `xme profile use <name>`")
		}
		name = f.Current
	}
	for _, p := range f.Profiles {
		if SameName(p.Name, name) {
			stored, state := p.Key()
			key, ks := r.chooseKey(stored, state)
			return Environment{
				Identity:  Identity{Kind: IdentitySaved, Name: p.Name, Address: p.BaseURL},
				Source:    src,
				APIKey:    key,
				KeySource: ks,
				KeyState:  state,
			}, nil
		}
	}
	return Environment{}, &Error{Kind: KindNotFound, Reason: ReasonNotFound,
		Msg: fmt.Sprintf("profile %q (from %s) does not exist", name, src.Label())}
}

// chooseKey ranks the flag, the stored key and XME_API_KEY; the env var fills in only when
// the entry holds no key at all, and an invalid stored key is never presented.
func (r *Resolver) chooseKey(stored string, state KeyState) (string, KeySource) {
	switch {
	case r.sources.APIKeyFlag != "":
		return r.sources.APIKeyFlag, KeySourceFlag
	case state == KeyStored:
		return stored, KeySourceStored
	case state == KeyNone && r.sources.APIKeyEnv != "":
		return r.sources.APIKeyEnv, KeySourceEnv
	}
	return "", KeySourceNone
}
