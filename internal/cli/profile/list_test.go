package profile

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/config"
	"github.com/xme-digital/xme-cli/internal/prompt"
)

func seed(t *testing.T, h *harness) {
	t.Helper()
	s := config.NewProfileStore(h.dir, nil)
	for _, p := range [][2]string{{"dev", "https://dev.xme.example.test"}, {"prod", "https://prod.xme.example.test"}} {
		if _, err := s.Add(p[0], p[1]); err != nil {
			t.Fatal(err)
		}
	}
}

func TestListTable(t *testing.T) {
	h := &harness{dir: t.TempDir()}
	seed(t, h)
	if err := h.run(t, nil, "list"); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
	if len(lines) != 3 || strings.Fields(lines[0])[0] != "CURRENT" {
		t.Fatalf("out = %q", h.out.String())
	}
	if f := strings.Fields(lines[1]); len(f) != 3 || f[0] != "*" || f[1] != "dev" {
		t.Errorf("row1 = %q", lines[1])
	}
	if f := strings.Fields(lines[2]); len(f) != 2 || f[0] != "prod" {
		t.Errorf("row2 = %q", lines[2])
	}
}

func TestListJSONAndEmpty(t *testing.T) {
	h := &harness{dir: t.TempDir()}
	if err := h.run(t, nil, "-o", "json", "list"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h.out.String(), `"profiles": []`) {
		t.Errorf("out = %q", h.out.String())
	}
	seed(t, h)
	if err := h.run(t, nil, "-o", "json", "list"); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Profiles []profileJSON `json:"profiles"`
	}
	if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Profiles) != 2 || !got.Profiles[0].Current || got.Profiles[1].Current {
		t.Errorf("profiles = %+v", got.Profiles)
	}
}

func TestShow(t *testing.T) {
	h := &harness{dir: t.TempDir()}
	seed(t, h)
	if err := h.run(t, nil, "show", "DEV"); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"dev", "https://dev.xme.example.test", "yes"} {
		if !strings.Contains(h.out.String(), w) {
			t.Errorf("out %q lacks %q", h.out.String(), w)
		}
	}
	err := h.run(t, nil, "show", "qa")
	if reasonOf(err) != config.ReasonNotFound || !strings.Contains(err.Error(), "qa") {
		t.Errorf("err = %v", err)
	}
	err = h.run(t, nil, "show")
	if reasonOf(err) != config.ReasonInputMissing {
		t.Errorf("err = %v", err)
	}
	if err := h.run(t, &prompt.Fake{Selects: []string{"prod"}}, "--interactive", "show"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h.out.String(), "prod") || !strings.Contains(h.out.String(), "no") {
		t.Errorf("out = %q", h.out.String())
	}
}
