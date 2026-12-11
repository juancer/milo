package system

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// go-librespot is GPL-3.0 and Milo is Apache-2.0, so it is never linked or embedded: install
// downloads the pinned upstream release, checks its SHA-256 and drops the program next to Milo.
const (
	librespotVersion = "v0.10.8"
	librespotBase    = "https://github.com/devgianlu/go-librespot/releases/download/" + librespotVersion + "/"
	librespotPath    = "/usr/local/bin/go-librespot"
)

type librespotAsset struct{ name, sha256 string }

// librespotAssets maps GOARCH to the release archive. 32-bit Raspberry Pi OS uses the armv6 build.
var librespotAssets = map[string]librespotAsset{
	"arm64": {"go-librespot_linux_arm64.tar.gz", "eb479598e2fc42654c10541621bb4762d20f3af751d9fe528836b63faa0a6444"},
	"arm":   {"go-librespot_linux_armv6.tar.gz", "ad373b8a3d20692c423ba9270af7584c4d643ba15efe357a8367210bdba2e455"},
	"amd64": {"go-librespot_linux_x86_64.tar.gz", "e6998d8b8f37d759f649677f67559988e6a1bef858b7ed16a1efb9cb2e6c817e"},
}

// maxLibrespotBinary caps the unpacked program; the real one is about 15 MB.
const maxLibrespotBinary = 64 << 20

// installLibrespot makes sure dest holds go-librespot. An existing file is left alone, so an
// upgrade of Milo never replaces a copy the owner installed by hand.
func installLibrespot(ctx context.Context, out io.Writer, dest, base string, a librespotAsset) error {
	if _, err := os.Stat(dest); err == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+a.name, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", a.name, resp.Status)
	}
	archive, err := os.CreateTemp(filepath.Dir(dest), ".librespot-dl-*")
	if err != nil {
		return err
	}
	defer os.Remove(archive.Name())
	defer archive.Close()
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(archive, h), resp.Body); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != a.sha256 {
		return fmt.Errorf("download %s: checksum mismatch (got %s)", a.name, got)
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return err
	}
	gz, err := gzip.NewReader(archive)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%s has no go-librespot program", a.name)
		}
		if err != nil {
			return err
		}
		if hdr.Typeflag == tar.TypeReg && filepath.Base(hdr.Name) == "go-librespot" {
			break
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".librespot-install-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	n, err := io.Copy(tmp, io.LimitReader(tr, maxLibrespotBinary+1))
	if err == nil && n > maxLibrespotBinary {
		err = errors.New("go-librespot is larger than expected")
	}
	if err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), dest); err != nil {
		return err
	}
	fmt.Fprintf(out, "installed %s (go-librespot %s, for Spotify)\n", dest, librespotVersion)
	return nil
}

// installLibrespotDefault is the install step. Spotify is optional, so a failure (no Internet,
// unsupported architecture) is reported but never stops the install.
func installLibrespotDefault(ctx context.Context, out io.Writer) {
	a, ok := librespotAssets[runtime.GOARCH]
	if !ok {
		fmt.Fprintf(out, "note: no go-librespot build for %s; Spotify stays unavailable\n", runtime.GOARCH)
		return
	}
	if err := installLibrespot(ctx, out, librespotPath, librespotBase, a); err != nil {
		fmt.Fprintf(out, "warning: could not install go-librespot, Spotify stays unavailable: %v\n", err)
	}
}
