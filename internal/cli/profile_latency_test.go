//go:build latency

package cli_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Profile command latency NFR (spec §6): p95 <= 100 ms per command, no network, measured on
// the built binary over 50 runs per command. Pre-release only: `make test-latency`.
const (
	latencyRuns   = 50
	latencyBudget = 100 * time.Millisecond
)

func buildXME(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "xme")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	out, err := exec.Command("go", "build", "-o", bin, "../../cmd/xme").CombinedOutput()
	if err != nil {
		t.Fatalf("build xme: %v\n%s", err, out)
	}
	return bin
}

// cleanEnv drops the selection variables so the host shell never leaks in.
func cleanEnv(home string) []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "XME_") && !strings.HasPrefix(kv, "HOME=") && !strings.HasPrefix(kv, "USERPROFILE=") {
			env = append(env, kv)
		}
	}
	return append(env, "HOME="+home, "USERPROFILE="+home)
}

func TestProfileCommandLatency(t *testing.T) {
	bin := buildXME(t)
	env := cleanEnv(t.TempDir())
	run := func(args ...string) time.Duration {
		t.Helper()
		var stderr bytes.Buffer
		cmd := exec.Command(bin, args...)
		cmd.Env = env
		cmd.Stderr = &stderr
		start := time.Now()
		err := cmd.Run()
		d := time.Since(start)
		if err != nil {
			t.Fatalf("xme %s: %v (stderr %q)", strings.Join(args, " "), err, stderr.String())
		}
		return d
	}

	samples := map[string][]time.Duration{}
	for i := range latencyRuns {
		n := fmt.Sprintf("p%d", i)
		samples["add"] = append(samples["add"], run("profile", "add", n, "https://"+n+".xme.example.test"))
		samples["list"] = append(samples["list"], run("profile", "list"))
		samples["show"] = append(samples["show"], run("profile", "show", n))
		samples["use"] = append(samples["use"], run("profile", "use", n))
		samples["remove"] = append(samples["remove"], run("profile", "remove", n, "--yes"))
	}
	for _, name := range []string{"add", "list", "show", "use", "remove"} {
		got := p95(samples[name])
		t.Logf("profile %s p95 = %v", name, got)
		if got > latencyBudget {
			t.Errorf("profile %s p95 = %v, want <= %v", name, got, latencyBudget)
		}
	}
}
