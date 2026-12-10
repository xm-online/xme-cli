package config

// Kind classifies a config error; the CLI layer maps it to a clierr kind and exit code.
type Kind string

// Error kinds.
const (
	KindUsage    Kind = "usage"
	KindNotFound Kind = "not_found"
	KindConflict Kind = "conflict"
	KindGeneral  Kind = "general"
)

// Reason codes are a stable contract for agents and CI (contracts/cli.md §5).
const (
	ReasonInputMissing            = "profile.input_missing"
	ReasonInvalidName             = "profile.invalid_name"
	ReasonInvalidAddress          = "profile.invalid_address"
	ReasonConfirmationRequired    = "profile.confirmation_required"
	ReasonEnvNotSelected          = "env.not_selected"
	ReasonEnvAPIKeyMissing        = "env.api_key_missing"
	ReasonEnvInvalidAddress       = "env.invalid_address"
	ReasonEnvAPIKeyUnused         = "env.api_key_unused"
	ReasonNotFound                = "profile.not_found"
	ReasonNameTaken               = "profile.name_taken"
	ReasonFileUnreadable          = "profile.file_unreadable"
	ReasonFileMalformed           = "profile.file_malformed"
	ReasonFileVersionUnsupported  = "profile.file_version_unsupported"
	ReasonFileWriteFailed         = "profile.file_write_failed"
	ReasonCredentialsNotDiscarded = "profile.credentials_not_discarded"
)

// Error is a typed config error carrying a machine-readable Reason.
// It deliberately does not import clierr; the CLI layer maps Kind to an exit code.
type Error struct {
	Kind   Kind
	Reason string
	Msg    string
	Err    error
}

// Error implements error.
func (e *Error) Error() string { return e.Msg }

// Unwrap returns the underlying cause, if any.
func (e *Error) Unwrap() error { return e.Err }
