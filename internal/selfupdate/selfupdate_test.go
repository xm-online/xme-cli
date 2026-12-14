package selfupdate_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/xme-digital/xme-cli/internal/selfupdate"
	"github.com/xme-digital/xme-cli/internal/selfupdate/releasetest"
)

func serve(t *testing.T, latestTo string, rels ...releasetest.Release) *releasetest.Server {
	t.Helper()
	srv := releasetest.NewServer(latestTo, rels...)
	t.Cleanup(srv.Close)
	return srv
}

func client(srv *releasetest.Server) selfupdate.Client {
	return selfupdate.Client{HTTP: srv.Client(), BaseURL: srv.URL}
}

func TestLatest(t *testing.T) {
	srv := serve(t, "/tag/v0.0.7", releasetest.New("0.0.6"), releasetest.New("0.0.7"))
	got, err := client(srv).Latest(context.Background())
	if err != nil || got != "0.0.7" {
		t.Fatalf("Latest() = %q, %v; want 0.0.7", got, err)
	}
}

func TestLatest_NoRelease(t *testing.T) {
	srv := serve(t, "/releases")
	_, err := client(srv).Latest(context.Background())
	if !errors.Is(err, selfupdate.ErrNoRelease) {
		t.Fatalf("Latest() err = %v, want ErrNoRelease", err)
	}
}

func TestDownload(t *testing.T) {
	srv := serve(t, "/tag/v0.0.6", releasetest.New("0.0.6"))
	got, err := client(srv).Download(context.Background(), "0.0.6", "linux", "arm64")
	if err != nil {
		t.Fatal(err)
	}
	if want := releasetest.Binary("0.0.6", "linux", "arm64"); string(got) != want {
		t.Fatalf("Download() = %q, want %q", got, want)
	}
}

func TestDownload_NotFound(t *testing.T) {
	srv := serve(t, "/tag/v0.0.6", releasetest.New("0.0.6"))
	_, err := client(srv).Download(context.Background(), "9.9.9", "linux", "arm64")
	if !errors.Is(err, selfupdate.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestDownload_ChecksumMismatch(t *testing.T) {
	rel := releasetest.New("0.0.6")
	name := releasetest.ArchiveName("0.0.6", "linux", "arm64")
	rel.EditChecksums(func(l string) string {
		if strings.HasSuffix(l, "  "+name) {
			return strings.Repeat("0", 64) + "  " + name
		}
		return l
	})
	srv := serve(t, "/tag/v0.0.6", rel)
	_, err := client(srv).Download(context.Background(), "0.0.6", "linux", "arm64")
	if !errors.Is(err, selfupdate.ErrChecksum) {
		t.Fatalf("err = %v, want ErrChecksum", err)
	}
}

func TestDownload_ChecksumMissing(t *testing.T) {
	rel := releasetest.New("0.0.6")
	name := releasetest.ArchiveName("0.0.6", "linux", "arm64")
	rel.EditChecksums(func(l string) string {
		if strings.HasSuffix(l, "  "+name) {
			return ""
		}
		return l
	})
	srv := serve(t, "/tag/v0.0.6", rel)
	_, err := client(srv).Download(context.Background(), "0.0.6", "linux", "arm64")
	if !errors.Is(err, selfupdate.ErrChecksum) {
		t.Fatalf("err = %v, want ErrChecksum", err)
	}
}

func TestDownload_NoBinaryInArchive(t *testing.T) {
	rel := releasetest.New("0.0.6")
	name := releasetest.ArchiveName("0.0.6", "linux", "arm64")
	rel.SetArchive(name, releasetest.TarGz(map[string]string{"README.md": "readme\n"}))
	srv := serve(t, "/tag/v0.0.6", rel)
	_, err := client(srv).Download(context.Background(), "0.0.6", "linux", "arm64")
	if err == nil || errors.Is(err, selfupdate.ErrChecksum) || !strings.Contains(err.Error(), name) {
		t.Fatalf("err = %v, want a non-checksum error naming %s", err, name)
	}
}
