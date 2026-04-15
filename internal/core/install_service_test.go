package core

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tianchangNorth/curlmgr/internal/download"
	"github.com/tianchangNorth/curlmgr/internal/fsx"
	"github.com/tianchangNorth/curlmgr/internal/state"
)

func TestInstallUsesManifestChecksum(t *testing.T) {
	svc := newTestService(t)
	body := []byte("hello")
	withDownloadBody(t, body)

	writeManifest(t, svc, "hello", `name: hello
version: 1.0.0
source:
  type: url
  url: https://example.test/hello
checksum:
  sha256: deadbeef
`)
	if _, err := svc.Install(InstallRequest{Target: "hello"}); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected manifest checksum mismatch, got %v", err)
	}

	writeManifest(t, svc, "hello", `name: hello
version: 1.0.0
source:
  type: url
  url: https://example.test/hello
checksum:
  sha256: `+sha256Hex(body)+`
`)
	res, err := svc.Install(InstallRequest{Target: "hello"})
	if err != nil {
		t.Fatalf("install with manifest checksum: %v", err)
	}
	if !res.Installed {
		t.Fatal("expected fresh install")
	}
	if _, err := os.Stat(filepath.Join(svc.Paths.Apps, "hello", "1.0.0", "hello")); err != nil {
		t.Fatalf("expected installed binary: %v", err)
	}
}

func TestInstallUsesManifestBinaryPath(t *testing.T) {
	svc := newTestService(t)
	archiveBytes := zipArchive(t, map[string][]byte{
		"README.md":        []byte("not a binary"),
		"nested/tool-real": []byte("#!/bin/sh\nexit 0\n"),
	})
	withDownloadBody(t, archiveBytes)

	writeManifest(t, svc, "tool", `name: tool
version: 2.0.0
source:
  type: url
  url: https://example.test/tool.zip
install:
  binary_path: nested/tool-real
checksum:
  sha256: `+sha256Hex(archiveBytes)+`
`)
	if _, err := svc.Install(InstallRequest{Target: "tool"}); err != nil {
		t.Fatalf("install archive with binary_path: %v", err)
	}
	target, err := os.Readlink(filepath.Join(svc.Paths.Bin, "tool"))
	if err != nil {
		t.Fatalf("read bin link: %v", err)
	}
	if target != filepath.Join("..", "apps", "tool", "current", "tool-real") {
		t.Fatalf("unexpected bin link target: %s", target)
	}
	if _, err := os.Stat(filepath.Join(svc.Paths.Apps, "tool", "2.0.0", "tool-real")); err != nil {
		t.Fatalf("expected selected binary copied: %v", err)
	}
}

func TestInstallSameVersionSkipsExistingInstall(t *testing.T) {
	svc := newTestService(t)
	body := []byte("hello")
	hits := 0
	withDownloadHandler(t, func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = w.Write(body)
	})

	writeManifest(t, svc, "hello", `name: hello
version: 1.0.0
source:
  type: url
  url: https://example.test/hello
checksum:
  sha256: `+sha256Hex(body)+`
`)
	if _, err := svc.Install(InstallRequest{Target: "hello"}); err != nil {
		t.Fatalf("first install: %v", err)
	}
	res, err := svc.Install(InstallRequest{Target: "hello"})
	if err != nil {
		t.Fatalf("second install: %v", err)
	}
	if res.Installed {
		t.Fatal("expected second install to be skipped")
	}
	if hits != 1 {
		t.Fatalf("expected skip before redownload, got %d hits", hits)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func withDownloadBody(t *testing.T, body []byte) {
	t.Helper()
	withDownloadHandler(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	})
}

func withDownloadHandler(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	oldClient := download.DefaultHTTPClient
	download.DefaultHTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		rec := &responseRecorder{header: http.Header{}}
		handler(rec, req)
		return &http.Response{
			StatusCode: rec.statusCode(),
			Header:     rec.header,
			Body:       io.NopCloser(bytes.NewReader(rec.body.Bytes())),
			Request:    req,
		}, nil
	})}
	t.Cleanup(func() {
		download.DefaultHTTPClient = oldClient
	})
}

type responseRecorder struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func (r *responseRecorder) Header() http.Header {
	return r.header
}

func (r *responseRecorder) Write(body []byte) (int, error) {
	return r.body.Write(body)
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
}

func (r *responseRecorder) statusCode() int {
	if r.status == 0 {
		return http.StatusOK
	}
	return r.status
}

func newTestService(t *testing.T) Service {
	t.Helper()
	root := t.TempDir()
	paths := fsx.Paths{
		Root:      root,
		Apps:      filepath.Join(root, "apps"),
		Bin:       filepath.Join(root, "bin"),
		Cache:     filepath.Join(root, "cache"),
		Logs:      filepath.Join(root, "logs"),
		State:     filepath.Join(root, "state"),
		Manifests: filepath.Join(root, "manifests"),
		Registry:  filepath.Join(root, "registry"),
	}
	if err := fsx.EnsureDirs(paths); err != nil {
		t.Fatal(err)
	}
	return Service{Paths: paths, Store: state.New(paths.State)}
}

func writeManifest(t *testing.T, svc Service, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(svc.Paths.Manifests, name+".yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func sha256Hex(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func zipArchive(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
