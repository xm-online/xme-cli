package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/cli"
	"github.com/xme-digital/xme-cli/internal/output"
)

// Fake keys: no 6+ char substring of one appears in a test name, a path or another key.
const (
	redactFlagKey   = "zq7kd2mxp9vw4"
	redactEnvKey    = "nb5ht8cyr3je6"
	redactStoredKey = "wl2gf9sua4oi7"
	redactBadKey    = "bad inner space1"
)

// runExecute runs cli.Execute with a profile folder and env, returning stdout, stderr, error.
func runExecute(t *testing.T, dir string, env map[string]string, args ...string) (string, string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	err := cli.Execute(context.Background(), args, cli.Deps{
		Streams:   output.Streams{In: strings.NewReader(""), Out: &out, ErrOut: &errOut},
		Build:     cli.BuildInfo{Version: "test"},
		Getenv:    func(k string) string { return env[k] },
		ConfigDir: dir,
	})
	return out.String(), errOut.String(), err
}

func writeProfileFile(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

const storedKeysFile = `version: 1
profiles:
  - name: dev
    base_url: https://dev.xme.example.test
    api_key: ` + redactStoredKey + `
  - name: qa
    base_url: https://qa.xme.example.test
    api_key: "` + redactBadKey + `"
`

func assertRedacted(t *testing.T, got string, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if strings.Contains(got, k) {
			t.Fatalf("output leaks a key:\n%s", got)
		}
	}
	if !strings.Contains(got, "[redacted]") {
		t.Fatalf("output has no [redacted] marker:\n%s", got)
	}
}

// assertNoKey fails when stdout carries any of the keys (errors must not leak via stdout either).
func assertNoKey(t *testing.T, stdout string, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if strings.Contains(stdout, k) {
			t.Fatalf("stdout leaks a key:\n%s", stdout)
		}
	}
}

func TestExecuteRedactsFlagKeyInError(t *testing.T) {
	// The unknown command name echoes the flag key back, as an environment response might.
	stdout, stderr, err := runExecute(t, t.TempDir(), nil, "--api-key", redactFlagKey, redactFlagKey)
	if err == nil {
		t.Fatal("want an error")
	}
	assertNoKey(t, stdout, redactFlagKey)
	assertRedacted(t, stderr, redactFlagKey)
}

func TestExecuteRedactsEnvKeyInError(t *testing.T) {
	env := map[string]string{"XME_API_KEY": redactEnvKey}
	stdout, stderr, err := runExecute(t, t.TempDir(), env, redactEnvKey)
	if err == nil {
		t.Fatal("want an error")
	}
	assertNoKey(t, stdout, redactEnvKey)
	assertRedacted(t, stderr, redactEnvKey)
}

func TestExecuteRedactsKeysInJSONError(t *testing.T) {
	env := map[string]string{"XME_API_KEY": redactEnvKey}
	stdout, stderr, err := runExecute(t, t.TempDir(), env,
		"-o", "json", "--api-key", redactFlagKey, "profile", "use", redactFlagKey+"-"+redactEnvKey)
	if err == nil {
		t.Fatal("want an error")
	}
	assertNoKey(t, stdout, redactFlagKey, redactEnvKey)
	assertRedacted(t, stderr, redactFlagKey, redactEnvKey)
	if !strings.Contains(stderr, `"error"`) {
		t.Fatalf("not a JSON error body: %s", stderr)
	}
}

func TestExecuteRedactsEveryStoredKeyInError(t *testing.T) {
	for _, format := range []string{"table", "json"} {
		t.Run(format, func(t *testing.T) {
			dir := t.TempDir()
			writeProfileFile(t, dir, storedKeysFile)
			// `profile use` loads the file, then reports the unknown name, echoing both stored
			// keys (one valid, one invalid with an inner space).
			name := redactStoredKey + "/" + redactBadKey
			stdout, stderr, err := runExecute(t, dir, nil, "-o", format, "profile", "use", name)
			if err == nil {
				t.Fatal("want an error")
			}
			assertNoKey(t, stdout, redactStoredKey, redactBadKey)
			assertRedacted(t, stderr, redactStoredKey, redactBadKey)
		})
	}
}

func TestExecuteRedactsKeysInWarnings(t *testing.T) {
	// The http warning on stderr quotes the address; here the address carries the key.
	_, stderr, err := runExecute(t, t.TempDir(), nil,
		"--base-url", "http://"+redactFlagKey+".example.test", "--api-key", redactFlagKey, "profile", "resolve")
	if err != nil {
		t.Fatalf("resolve failed: %v\n%s", err, stderr)
	}
	if !strings.Contains(stderr, "Warning:") {
		t.Fatalf("expected an insecure-address warning, got %q", stderr)
	}
	assertRedacted(t, stderr, redactFlagKey)
}

func TestExecuteAdHocDoesNotReadProfileFile(t *testing.T) {
	dir := t.TempDir()
	writeProfileFile(t, dir, "version: [malformed")

	// Ad-hoc run: the malformed file is not read, so resolve succeeds.
	_, stderr, err := runExecute(t, dir, nil,
		"--base-url", "https://adhoc.xme.example.test", "--api-key", redactFlagKey, "profile", "resolve")
	if err != nil {
		t.Fatalf("ad-hoc run read the profile file: %v\n%s", err, stderr)
	}

	// Flag and env keys are still redacted on an ad-hoc run's error.
	env := map[string]string{"XME_API_KEY": redactEnvKey}
	_, stderr, err = runExecute(t, dir, env,
		"--base-url", "https://adhoc.xme.example.test", "--api-key", redactFlagKey, redactFlagKey+redactEnvKey)
	if err == nil {
		t.Fatal("want an error")
	}
	assertRedacted(t, stderr, redactFlagKey, redactEnvKey)
}

func TestExecuteRedactsKeysInJSONWarnings(t *testing.T) {
	stdout, stderr, err := runExecute(t, t.TempDir(), nil,
		"-o", "json", "--base-url", "http://"+redactFlagKey+".example.test", "--api-key", redactFlagKey, "profile", "resolve")
	if err != nil {
		t.Fatalf("resolve failed: %v\n%s", err, stderr)
	}
	var res struct {
		Warnings []output.Warning `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(stdout), &res); err != nil || len(res.Warnings) == 0 {
		t.Fatalf("expected a warnings array on stdout (%v): %s", err, stdout)
	}
	// AC-09 covers messages and warnings; the address in the data is what the user typed.
	for _, w := range res.Warnings {
		assertRedacted(t, w.Message, redactFlagKey)
		if !strings.Contains(w.Message, output.RedactedMark) {
			t.Fatalf("warning not redacted: %q", w.Message)
		}
	}
}

func TestExecuteBlankEnvKeyKeepsSpaces(t *testing.T) {
	env := map[string]string{"XME_API_KEY": "   "}
	_, stderr, err := runExecute(t, t.TempDir(), env, "no such command")
	if err == nil {
		t.Fatal("want an error")
	}
	if strings.Contains(stderr, "[redacted]") {
		t.Fatalf("blank key was redacted: %q", stderr)
	}
}

// A short flag key must not corrupt JSON data: only warning messages are redacted on stdout.
func TestExecuteShortKeyKeepsJSONIntact(t *testing.T) {
	stdout, stderr, err := runExecute(t, t.TempDir(), nil,
		"-o", "json", "--base-url", "https://example.test", "--api-key", "e", "profile", "resolve")
	if err != nil {
		t.Fatalf("resolve failed: %v\n%s", err, stderr)
	}
	var got struct {
		Environment struct {
			Address string `json:"address"`
			Source  string `json:"source"`
		} `json:"environment"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout is not the JSON contract: %v\n%s", err, stdout)
	}
	if got.Environment.Address != "https://example.test" || got.Environment.Source != "address_env" && got.Environment.Source != "address_flag" {
		t.Fatalf("data corrupted by redaction: %s", stdout)
	}
}

// The error is redacted once: a short key must not corrupt the stderr JSON envelope (R2).
func TestExecuteShortKeyKeepsErrorEnvelopeIntact(t *testing.T) {
	_, stderr, err := runExecute(t, t.TempDir(), nil, "-o", "json", "--api-key", "e", "profile", "show", "nope")
	if err == nil {
		t.Fatal("want an error")
	}
	var body struct {
		Error map[string]string `json:"error"`
	}
	if jerr := json.Unmarshal([]byte(stderr), &body); jerr != nil {
		t.Fatalf("stderr is not the JSON error envelope: %v\n%s", jerr, stderr)
	}
	if body.Error["code"] != "not_found" || body.Error["reason"] != "profile.not_found" {
		t.Fatalf("envelope corrupted: %s", stderr)
	}
}

// A key that is a substring of the mark keeps the mark intact, table and JSON (R2, F5).
func TestExecuteMarkSubstringKeyKeepsMark(t *testing.T) {
	dir := t.TempDir()
	writeProfileFile(t, dir, "version: 1\nprofiles:\n  - name: dev\n    base_url: https://dev.xme.example.test\n    api_key: dact\n")
	for _, format := range []string{"table", "json"} {
		_, stderr, err := runExecute(t, dir, nil, "-o", format, "profile", "show", "dact")
		if err == nil {
			t.Fatalf("%s: want an error", format)
		}
		if !strings.Contains(stderr, `"[redacted]"`) && !strings.Contains(stderr, `\"[redacted]\"`) {
			t.Fatalf("%s: mark not intact:\n%s", format, stderr)
		}
		if strings.Contains(stderr, "[re[") {
			t.Fatalf("%s: mark redacted twice:\n%s", format, stderr)
		}
	}
}
