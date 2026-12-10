package cli_test

import (
	"bytes"
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/xme-digital/xme-cli/internal/cli"
	"github.com/xme-digital/xme-cli/internal/output"
)

// Profile command latency NFR: p95 <= 100 ms per command, no network.
const (
	latencyRuns   = 20
	latencyBudget = 100 * time.Millisecond
)

func timedRun(t *testing.T, dir string, args ...string) time.Duration {
	t.Helper()
	var out, errOut bytes.Buffer
	deps := cli.Deps{
		Streams:   output.Streams{In: strings.NewReader(""), Out: &out, ErrOut: &errOut},
		Build:     cli.BuildInfo{Version: "test"},
		Getenv:    func(string) string { return "" },
		ConfigDir: dir,
	}
	start := time.Now()
	err := cli.Execute(context.Background(), args, deps)
	d := time.Since(start)
	if err != nil {
		t.Fatalf("xme %s: %v (stderr %q)", strings.Join(args, " "), err, errOut.String())
	}
	return d
}

func p95(ds []time.Duration) time.Duration {
	s := append([]time.Duration(nil), ds...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return s[(len(s)*95+99)/100-1]
}

func TestProfileCommandLatency(t *testing.T) {
	dir := t.TempDir()
	samples := map[string][]time.Duration{}
	record := func(name string, d time.Duration) { samples[name] = append(samples[name], d) }

	for i := 0; i < latencyRuns; i++ {
		n := fmt.Sprintf("p%d", i)
		url := fmt.Sprintf("https://%s.xme.example.test", n)
		record("add", timedRun(t, dir, "profile", "add", n, url))
		record("list", timedRun(t, dir, "profile", "list"))
		record("show", timedRun(t, dir, "profile", "show", n))
		record("use", timedRun(t, dir, "profile", "use", n))
		record("remove", timedRun(t, dir, "profile", "remove", n, "--yes"))
	}

	for _, name := range []string{"add", "list", "show", "use", "remove"} {
		if got := p95(samples[name]); got > latencyBudget {
			t.Errorf("profile %s p95 = %v, want <= %v", name, got, latencyBudget)
		}
	}
}

func TestP95(t *testing.T) {
	var ds []time.Duration
	for i := 1; i <= 100; i++ {
		ds = append(ds, time.Duration(i)*time.Millisecond)
	}
	if got := p95(ds); got != 95*time.Millisecond {
		t.Errorf("p95 = %v, want 95ms", got)
	}
	if got := p95([]time.Duration{time.Second}); got != time.Second {
		t.Errorf("p95 single = %v", got)
	}
}
