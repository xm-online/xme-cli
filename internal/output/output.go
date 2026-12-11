// Package output renders command results and errors as table or JSON.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Format is the value of the global --output flag.
type Format string

// Supported output formats.
const (
	FormatTable Format = "table"
	FormatJSON  Format = "json"
)

// ParseFormat validates an --output value.
func ParseFormat(s string) (Format, error) {
	switch f := Format(s); f {
	case FormatTable, FormatJSON:
		return f, nil
	default:
		return "", fmt.Errorf("unsupported output format %q (want table or json)", s)
	}
}

// Streams are the IO streams a command uses; data goes to Out, diagnostics to ErrOut.
type Streams struct {
	In     io.Reader
	Out    io.Writer
	ErrOut io.Writer
}

// StdStreams returns the process standard streams.
func StdStreams() Streams {
	return Streams{In: os.Stdin, Out: os.Stdout, ErrOut: os.Stderr}
}

// JSON writes v as indented JSON followed by a newline.
func JSON(w io.Writer, v any) error {
	if o, ok := w.(*redactingOut); ok {
		v = redactWarnings(v, o.r.Redact)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// Warning is a non-fatal diagnostic attached to a command result.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// NonNil returns ws, or an empty slice when nil, so JSON renders `[]` instead of `null`.
func NonNil(ws []Warning) []Warning {
	if ws == nil {
		return []Warning{}
	}
	return ws
}

// Warnings prints each warning as `Warning: <message>` to w in table mode. In JSON mode it
// prints nothing: warnings travel in the result's top-level `warnings` array.
func Warnings(w io.Writer, f Format, ws []Warning) {
	if f == FormatJSON {
		return
	}
	for _, x := range ws {
		_, _ = fmt.Fprintf(w, "Warning: %s\n", x.Message)
	}
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message"`
}

// Error renders err to w: `{"error":{"code","reason","message"}}` (reason omitted when empty)
// for JSON, `Error: <message>` otherwise.
func Error(w io.Writer, f Format, code, reason string, err error) {
	if f == FormatJSON {
		_ = JSON(w, errorBody{Error: errorDetail{Code: code, Reason: reason, Message: err.Error()}})
		return
	}
	_, _ = fmt.Fprintf(w, "Error: %v\n", err)
}

// WarnInsecureAddress is the warning code for an unencrypted (http://) environment address.
const WarnInsecureAddress = "profile.insecure_address"
