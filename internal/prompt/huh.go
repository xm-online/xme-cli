package prompt

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/x/term"

	"github.com/xme-digital/xme-cli/internal/output"
)

// Huh is the charmbracelet/huh-backed Prompter. Forms read from In and render to ErrOut,
// keeping stdout free for data.
type Huh struct {
	streams output.Streams
}

// NewHuh returns a Prompter using the given streams.
func NewHuh(s output.Streams) *Huh { return &Huh{streams: s} }

func (h *Huh) run(f huh.Field) error {
	err := huh.NewForm(huh.NewGroup(f)).
		WithInput(h.streams.In).
		WithOutput(h.streams.ErrOut).
		Run()
	if errors.Is(err, huh.ErrUserAborted) {
		return ErrAborted
	}
	if err != nil {
		return fmt.Errorf("prompt: %w", err)
	}
	return nil
}

// Text asks for free text; huh re-asks with the validation message while validate rejects.
// Piped input: one line, a rejection fails with ErrRejected.
func (h *Huh) Text(title string, validate func(string) error) (string, error) {
	if !isTerminal(h.streams.In) {
		return h.pipedOnce(title, validate)
	}
	var v string
	in := huh.NewInput().Title(title).Value(&v)
	if validate != nil {
		in = in.Validate(validate)
	}
	if err := h.run(in); err != nil {
		return "", err
	}
	return v, nil
}

// Select asks the user to pick one of options.
func (h *Huh) Select(title string, options []string) (string, error) {
	if len(options) == 0 {
		return "", errors.New("prompt: no options to select from")
	}
	if !isTerminal(h.streams.In) {
		return h.pipedOnce(title, func(s string) error {
			if slices.Contains(options, s) {
				return nil
			}
			return errors.New("not an option")
		})
	}
	var v string
	sel := huh.NewSelect[string]().Title(title).Options(huh.NewOptions(options...)...).Value(&v)
	if err := h.run(sel); err != nil {
		return "", err
	}
	return v, nil
}

// Confirm asks a yes/no question.
func (h *Huh) Confirm(title string) (bool, error) {
	if !isTerminal(h.streams.In) {
		a, err := h.pipedOnce(title, func(s string) error {
			switch strings.ToLower(s) {
			case "y", "yes", "n", "no":
				return nil
			}
			return errors.New("answer y or n")
		})
		if err != nil {
			return false, err
		}
		return strings.HasPrefix(strings.ToLower(a), "y"), nil
	}
	var v bool
	if err := h.run(huh.NewConfirm().Title(title).Value(&v)); err != nil {
		return false, err
	}
	return v, nil
}

// Secret asks for a secret. On a terminal it shows a hidden prompt; otherwise it reads
// one line at a time from In (a piped key) until validate accepts one. The value is never
// written to Out or ErrOut. End of input before an accepted line aborts.
func (h *Huh) Secret(title string, validate func(string) error) (string, error) {
	if isTerminal(h.streams.In) {
		var v string
		in := huh.NewInput().Title(title).EchoMode(huh.EchoModePassword).Value(&v)
		if validate != nil {
			in = in.Validate(validate)
		}
		if err := h.run(in); err != nil {
			return "", err
		}
		return v, nil
	}
	return h.pipedLine(validate)
}

// pipedOnce reads one line from a non-terminal In; a rejection fails with ErrRejected naming
// title only. Nothing read is echoed or quoted. End of input aborts.
func (h *Huh) pipedOnce(title string, validate func(string) error) (string, error) {
	line, ok, err := readLine(h.streams.In)
	if err != nil {
		return "", fmt.Errorf("prompt: %w", err)
	}
	if !ok {
		return "", ErrAborted
	}
	if validate != nil && validate(line) != nil {
		return "", rejected(title)
	}
	return line, nil
}

// pipedLine reads one line at a time from a non-terminal In until validate (may be nil)
// accepts one. A rejection is not printed (stderr stays clean for -o json; review-2026-12-11-3
// S3); the next line is read. Used for Secret only, whose validator never quotes the value.
// End of input aborts; after a rejection the abort names the last rule.
func (h *Huh) pipedLine(validate func(string) error) (string, error) {
	var last error
	for {
		line, ok, err := readLine(h.streams.In)
		if err != nil {
			return "", fmt.Errorf("prompt: %w", err)
		}
		if !ok {
			if last != nil {
				return "", fmt.Errorf("%w: no accepted answer, last one rejected: %s", ErrAborted, last.Error())
			}
			return "", ErrAborted
		}
		if validate != nil {
			if verr := validate(line); verr != nil {
				last = verr
				continue
			}
		}
		return line, nil
	}
}

func isTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	return ok && term.IsTerminal(f.Fd())
}

// maxLineBytes caps one piped line.
const maxLineBytes = 4096

// readLine reads one line byte by byte so later lines stay unread on a shared reader.
// ok is false when the input ended with nothing read.
func readLine(r io.Reader) (line string, ok bool, err error) {
	var sb strings.Builder
	buf := make([]byte, 1)
	for {
		n, rerr := r.Read(buf)
		if n == 1 {
			ok = true
			if buf[0] == '\n' {
				break
			}
			if sb.Len() >= maxLineBytes {
				return "", false, ErrLineTooLong
			}
			sb.WriteByte(buf[0])
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				break
			}
			return "", false, rerr
		}
	}
	return strings.TrimSuffix(sb.String(), "\r"), ok, nil
}
