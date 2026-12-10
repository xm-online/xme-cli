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
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error renders err to w: `{"error":{"code","message"}}` for JSON, `Error: <message>` otherwise.
func Error(w io.Writer, f Format, code string, err error) {
	if f == FormatJSON {
		_ = JSON(w, errorBody{Error: errorDetail{Code: code, Message: err.Error()}})
		return
	}
	_, _ = fmt.Fprintf(w, "Error: %v\n", err)
}
