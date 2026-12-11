package output

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// RedactedMark replaces every known key in printed text.
const RedactedMark = "[redacted]"

// Redactor removes the full value of every known API key from text. It is safe for concurrent use.
// Only full values are removed; a partial or truncated echo is left as is.
type Redactor struct {
	mu   sync.Mutex
	keys []string // longest first
	repl *strings.Replacer
}

// NewRedactor returns a redactor that knows no key yet.
func NewRedactor() *Redactor { return &Redactor{} }

// Add registers a key value and the escaped forms a message may carry it in: Go-quoted (%q)
// and JSON-escaped. Empty or blank values and values already known are ignored.
func (r *Redactor) Add(key string) {
	if strings.TrimSpace(key) == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	added := false
	for _, form := range escapedForms(key) {
		if !slices.Contains(r.keys, form) {
			r.keys = append(r.keys, form)
			added = true
		}
	}
	if !added {
		return
	}
	sort.SliceStable(r.keys, func(i, j int) bool { return len(r.keys[i]) > len(r.keys[j]) })
	pairs := make([]string, 0, 2*len(r.keys))
	for _, k := range r.keys {
		pairs = append(pairs, k, RedactedMark)
	}
	r.repl = strings.NewReplacer(pairs...)
}

// escapedForms returns key, its Go-quoted inner form and its JSON-escaped inner form,
// without duplicates (login AC-09; review-2026-12-11-3 S2).
func escapedForms(key string) []string {
	forms := []string{key}
	quoted := strconv.Quote(key)
	forms = append(forms, quoted[1:len(quoted)-1])
	if b, err := json.Marshal(key); err == nil {
		forms = append(forms, string(b[1:len(b)-1]))
	}
	slices.Sort(forms)
	return slices.Compact(forms)
}

// Redact replaces every known key in s with [redacted], longest keys first.
func (r *Redactor) Redact(s string) string {
	r.mu.Lock()
	repl := r.repl
	r.mu.Unlock()
	if repl == nil {
		return s
	}
	// One pass: a replaced mark is never scanned again.
	return repl.Replace(s)
}

// LineWriter redacts line by line: text is held until its newline (or Flush) so a key split
// across writes is still found. Use it for diagnostics and errors, never for interactive prompts.
type LineWriter struct {
	r   *Redactor
	w   io.Writer
	mu  sync.Mutex
	buf []byte
}

// Writer wraps w so everything written through it is redacted.
func (r *Redactor) Writer(w io.Writer) *LineWriter { return &LineWriter{r: r, w: w} }

// Write buffers p and emits every complete line, redacted.
func (l *LineWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf = append(l.buf, p...)
	i := bytes.LastIndexByte(l.buf, '\n')
	if i < 0 {
		return len(p), nil
	}
	chunk := string(l.buf[:i+1])
	l.buf = append(l.buf[:0], l.buf[i+1:]...)
	if _, err := io.WriteString(l.w, l.r.Redact(chunk)); err != nil {
		return len(p), err
	}
	return len(p), nil
}

// Flush emits a pending incomplete line, redacted.
func (l *LineWriter) Flush() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.buf) == 0 {
		return nil
	}
	s := string(l.buf)
	l.buf = nil
	_, err := io.WriteString(l.w, l.r.Redact(s))
	return err
}

// Out wraps the data stream. Bytes pass through unchanged (data never holds a full key, and
// redacting it would break the JSON contract when a key is short); JSON redacts the messages
// of a result's top-level Warnings when written to it.
func (r *Redactor) Out(w io.Writer) io.Writer { return &redactingOut{w: w, r: r} }

type redactingOut struct {
	w io.Writer
	r *Redactor
}

func (o *redactingOut) Write(p []byte) (int, error) { return o.w.Write(p) }

var warningsType = reflect.TypeOf([]Warning(nil))

// redactWarnings returns a copy of v (a struct or a pointer to one) whose top-level
// `Warnings []Warning` field has every message redacted. Other values are returned as is.
func redactWarnings(v any, redact func(string) string) any {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer && !rv.IsNil() {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return v
	}
	cp := reflect.New(rv.Type()).Elem()
	cp.Set(rv)
	f := cp.FieldByName("Warnings")
	if !f.IsValid() || f.Type() != warningsType || !f.CanSet() {
		return v
	}
	ws := make([]Warning, f.Len())
	for i := range ws {
		w := f.Index(i).Interface().(Warning)
		w.Message = redact(w.Message)
		ws[i] = w
	}
	f.Set(reflect.ValueOf(ws))
	return cp.Interface()
}
