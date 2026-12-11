package config

import "strings"

// IdentityKind distinguishes saved profiles from ad-hoc environments.
type IdentityKind string

const (
	// IdentitySaved is a named profile stored in the profiles file.
	IdentitySaved IdentityKind = "saved"
	// IdentityAdHoc is an environment given by flags or env vars; it never carries a saved name.
	IdentityAdHoc IdentityKind = "ad_hoc"
)

// Identity is what credentials bind to: the profile (or ad-hoc) plus its normalized address.
type Identity struct {
	Kind    IdentityKind
	Name    string
	Address string
}

// Key is the credential lookup key: kind, lowercased name and address.
// An address changed by hand yields a different key.
func (i Identity) Key() string {
	return string(i.Kind) + "\x00" + strings.ToLower(i.Name) + "\x00" + i.Address
}
