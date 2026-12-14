// Package update implements `xme update`: replace the running binary with a checksum-verified
// GitHub release (latest or --version), or report with --check. It never prompts or calls sudo.
package update

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xme-digital/xme-cli/internal/cli/clierr"
	"github.com/xme-digital/xme-cli/internal/output"
	"github.com/xme-digital/xme-cli/internal/selfupdate"
)

// Deps are the dependencies of the update command.
type Deps struct {
	Streams output.Streams
	// Version is the running build version (BuildInfo.Version).
	Version string
	// HTTPClient downloads releases; nil means a client with a 60 s timeout.
	HTTPClient *http.Client
	// BaseURL is the releases page; empty means selfupdate.DefaultBaseURL.
	BaseURL string
	// Executable returns the running binary path; nil means os.Executable.
	Executable func() (string, error)
	// Platform is "goos/goarch"; empty means the running platform.
	Platform string
	// Format returns the --output format.
	Format func() output.Format
}

type options struct {
	Version string
	Check   bool
	Format  output.Format
}

type checkJSON struct {
	Current         string `json:"current"`
	Latest          string `json:"latest"`
	UpdateAvailable bool   `json:"update_available"`
}

type updateJSON struct {
	Previous string           `json:"previous"`
	Current  string           `json:"current"`
	Path     string           `json:"path"`
	Updated  bool             `json:"updated"`
	Warnings []output.Warning `json:"warnings"`
}

var supported = map[string]bool{"darwin/amd64": true, "darwin/arm64": true, "linux/amd64": true, "linux/arm64": true}

// NewCmd returns `xme update`.
func NewCmd(deps Deps) *cobra.Command {
	var opts options
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update xme to the latest release, or to --version",
		Long: "Update xme to the latest release (or --version, downgrades allowed) from GitHub Releases.\n" +
			"The download is verified against the release checksums and replaces the binary atomically.\n" +
			"--check only reports whether a newer version exists. When the binary is not writable,\n" +
			"run: sudo xme update",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if deps.Format != nil {
				opts.Format = deps.Format()
			}
			return runUpdate(cmd.Context(), deps, opts)
		},
	}
	cmd.Flags().StringVar(&opts.Version, "version", "", "version to install, e.g. 1.2.3 (default: latest release)")
	cmd.Flags().BoolVar(&opts.Check, "check", false, "only report whether a newer version exists")
	return cmd
}

func runUpdate(ctx context.Context, deps Deps, opts options) error {
	if ctx == nil {
		ctx = context.Background()
	}
	target := ""
	if opts.Version != "" {
		if opts.Check {
			return clierr.Usage("--check and --version cannot be combined")
		}
		v, err := selfupdate.Normalize(opts.Version)
		if err != nil {
			return clierr.Usage("--version: %v", err)
		}
		target = v
	}
	plat := deps.Platform
	if plat == "" {
		plat = runtime.GOOS + "/" + runtime.GOARCH
	}
	if !supported[plat] {
		return clierr.WithReason(clierr.Conflict("xme update supports macOS and Linux on amd64/arm64, not %s", plat),
			"update.unsupported_platform")
	}
	client := selfupdate.Client{HTTP: deps.HTTPClient, BaseURL: deps.BaseURL}
	current := strings.TrimPrefix(deps.Version, "v")
	dev := selfupdate.IsDev(current)

	if opts.Check {
		latest, err := client.Latest(ctx)
		if err != nil {
			return err
		}
		return writeCheck(deps.Streams, opts.Format, dev, checkJSON{
			Current: current, Latest: latest, UpdateAvailable: !dev && selfupdate.Compare(latest, current) > 0,
		})
	}
	if dev {
		return clierr.WithReason(clierr.Conflict(
			"xme %s is a development build; install a release with install.sh instead", current), "update.dev_build")
	}
	if target == "" {
		latest, err := client.Latest(ctx)
		if err != nil {
			return err
		}
		target = latest
	}
	exePath, err := executable(deps)
	if err != nil {
		return err
	}
	res := updateJSON{Previous: current, Current: target, Path: exePath, Warnings: []output.Warning{}}
	if selfupdate.Compare(target, current) == 0 {
		res.Current = current
		return writeUpdate(deps.Streams, opts.Format, res)
	}
	if selfupdate.Compare(target, current) < 0 {
		res.Warnings = append(res.Warnings, output.Warning{
			Code: "update.downgrade", Message: fmt.Sprintf("downgrading from %s to %s", current, target),
		})
	}
	goos, goarch, _ := strings.Cut(plat, "/")
	bin, err := client.Download(ctx, target, goos, goarch)
	if err != nil {
		return mapDownloadErr(err, target)
	}
	path, err := selfupdate.Replace(exePath, bin)
	if err != nil {
		if errors.Is(err, selfupdate.ErrPermission) {
			return clierr.WithReason(clierr.Conflict(
				"cannot replace %s: permission denied; run: sudo xme update", path), "update.no_permission")
		}
		return err
	}
	res.Path, res.Updated = path, true
	return writeUpdate(deps.Streams, opts.Format, res)
}

func executable(deps Deps) (string, error) {
	f := deps.Executable
	if f == nil {
		f = os.Executable
	}
	p, err := f()
	if err != nil {
		return "", fmt.Errorf("locate the running xme binary: %w", err)
	}
	return p, nil
}

func mapDownloadErr(err error, version string) error {
	switch {
	case errors.Is(err, selfupdate.ErrNotFound):
		return clierr.WithReason(clierr.NotFound("xme %s not found in releases: %w", version, err),
			"update.version_not_found")
	case errors.Is(err, selfupdate.ErrChecksum):
		return clierr.WithReason(clierr.Conflict("%w; nothing was changed", err), "update.checksum_mismatch")
	default:
		return err
	}
}

func writeCheck(st output.Streams, f output.Format, dev bool, r checkJSON) error {
	if f == output.FormatJSON {
		return output.JSON(st.Out, r)
	}
	var err error
	switch {
	case dev:
		_, err = fmt.Fprintf(st.Out, "current %s (development build), latest %s\n", r.Current, r.Latest)
	case r.UpdateAvailable:
		_, err = fmt.Fprintf(st.Out, "current %s, latest %s (update available)\n", r.Current, r.Latest)
	default:
		_, err = fmt.Fprintf(st.Out, "xme %s is up to date\n", r.Current)
	}
	return err
}

func writeUpdate(st output.Streams, f output.Format, r updateJSON) error {
	if f == output.FormatJSON {
		return output.JSON(st.Out, r)
	}
	output.Warnings(st.ErrOut, f, r.Warnings)
	var err error
	if r.Updated {
		_, err = fmt.Fprintf(st.Out, "updated xme %s → %s (%s)\n", r.Previous, r.Current, r.Path)
	} else {
		_, err = fmt.Fprintf(st.Out, "xme %s is up to date\n", r.Current)
	}
	return err
}
