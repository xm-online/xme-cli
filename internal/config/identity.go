package config

// IdentityKind distinguishes saved profiles from ad-hoc environments.
type IdentityKind string

const (
	// IdentitySaved is a named profile stored in the profiles file.
	IdentitySaved IdentityKind = "saved"
	// IdentityAdHoc is an environment given by flags or env vars; it never carries a saved name.
	IdentityAdHoc IdentityKind = "ad_hoc"
)

// Identity names the resolved environment: the profile (or ad-hoc) plus its normalized address.
type Identity struct {
	Kind    IdentityKind
	Name    string
	Address string
}
