package prompt

import "errors"

// ErrAborted is returned when the user cancels a prompt (Ctrl+C / Esc) or no answer is available.
// Callers exit non-zero and save nothing.
var ErrAborted = errors.New("prompt aborted")

// ErrLineTooLong is returned when a piped answer exceeds the line length cap (4 KiB).
// Its message never contains the line.
var ErrLineTooLong = errors.New("input line too long")

// Prompter asks for interactive input. It is only used under --interactive and
// fills the same options structs that flags fill.
type Prompter interface {
	// Text asks for free text; validate (may be nil) rejects input and the prompt re-asks.
	Text(title string, validate func(string) error) (string, error)
	// Select asks the user to pick one of options.
	Select(title string, options []string) (string, error)
	// Confirm asks a yes/no question.
	Confirm(title string) (bool, error)
	// Secret asks for a secret without echoing it: a hidden prompt on a terminal, one line
	// from input otherwise. validate (may be nil) rejects input and the prompt re-asks.
	Secret(title string, validate func(string) error) (string, error)
}
