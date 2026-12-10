package prompt

import (
	"errors"
	"fmt"

	"github.com/charmbracelet/huh"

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
func (h *Huh) Text(title string, validate func(string) error) (string, error) {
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
	var v string
	sel := huh.NewSelect[string]().Title(title).Options(huh.NewOptions(options...)...).Value(&v)
	if err := h.run(sel); err != nil {
		return "", err
	}
	return v, nil
}

// Confirm asks a yes/no question.
func (h *Huh) Confirm(title string) (bool, error) {
	var v bool
	if err := h.run(huh.NewConfirm().Title(title).Value(&v)); err != nil {
		return false, err
	}
	return v, nil
}
