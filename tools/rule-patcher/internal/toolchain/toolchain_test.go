// SPDX-License-Identifier: GPL-3.0-only
package toolchain

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/liyin/customized-proxy-rules/tools/rule-patcher/internal/config"
)

func TestExtractExecutable(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "tool.tar.gz")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	body := []byte("binary")
	if err := tw.WriteHeader(&tar.Header{Name: "nested/sing-box", Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "sing-box")
	if err := extractExecutable(archive, "sing-box", target); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "binary" {
		t.Fatalf("unexpected content %q", data)
	}
}

type archiveTransport map[string][]byte

func (a archiveTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	data, ok := a[r.URL.String()]
	if !ok {
		return nil, fmt.Errorf("unexpected download %s", r.URL)
	}
	return &http.Response{
		Request: r, StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(data)),
	}, nil
}

func TestPrepareCoresWithoutConverter(t *testing.T) {
	archives := archiveTransport{}
	previous := http.DefaultTransport
	http.DefaultTransport = archives
	t.Cleanup(func() { http.DefaultTransport = previous })
	archive := func(name string) config.Binary {
		t.Helper()
		var data bytes.Buffer
		gz := gzip.NewWriter(&data)
		if name == "sing-box" {
			tw := tar.NewWriter(gz)
			if err := tw.WriteHeader(&tar.Header{Name: name, Size: int64(len(name)), Typeflag: tar.TypeReg}); err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(tw, name); err != nil {
				t.Fatal(err)
			}
			if err := tw.Close(); err != nil {
				t.Fatal(err)
			}
		} else if _, err := io.WriteString(gz, name); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
		url := "https://example.org/" + name
		archives[url] = data.Bytes()
		return config.Binary{URL: url, SHA256: fmt.Sprintf("%x", sha256.Sum256(data.Bytes()))}
	}
	lock := config.Toolchain{SingBox: archive("sing-box"), Mihomo: archive("mihomo")}
	cache := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	paths, err := PrepareCores(t.Context(), lock, cache)
	if err != nil {
		t.Fatal(err)
	}
	if paths.Converter != "" || !ready(paths, lock) {
		t.Fatal("invalid cores-only installation")
	}
	clear(archives)
	if cached, err := PrepareCores(t.Context(), lock, cache); err != nil || cached != paths {
		t.Fatalf("expected offline cache hit: %v, %v", cached, err)
	}
	if err := os.WriteFile(paths.Mihomo, []byte("corrupt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if ready(paths, lock) {
		t.Fatal("accepted modified cached core")
	}
}
