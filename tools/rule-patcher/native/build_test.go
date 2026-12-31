// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/liyin/customized-proxy-rules/tools/rule-patcher/internal/toolchain"
)

func sourceTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{"mihomo", "sing-box"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for rel, text := range files {
		if err := os.WriteFile(filepath.Join(root, rel), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestEmptyNativeSources(t *testing.T) {
	root := sourceTree(t, map[string]string{"README.md": "# Usage", "mihomo/.gitkeep": "", "sing-box/.gitkeep": ""})
	out := filepath.Join(t.TempDir(), "out")
	n, err := build(t.Context(), root, out, toolchain.Paths{})
	if err != nil || n != 0 {
		t.Fatalf("empty build: count=%d err=%v", n, err)
	}
	if _, err := os.Lstat(out); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("empty build left output: %v", err)
	}
}

func TestInvalidSources(t *testing.T) {
	for _, tc := range []struct{ path, text, want string }{
		{"mihomo/file.yaml", "x", ".list extension"},
		{"sing-box/.json", "x", ".json extension"},
		{"mihomo/empty.list", "  # test\r\n// test", "no classical rules"},
		{"mihomo/bad.list", "PROCESS-NAME,", "line 1"},
		{"sing-box/empty.json", `{"rules":[]}`, "empty rules array"},
		{"sing-box/empty.json", `{"rules":[{}]}`, "empty rules[0]"},
	} {
		root := sourceTree(t, map[string]string{tc.path: tc.text})
		assertInvalidBuild(t, root, toolchain.Paths{}, tc.path, tc.want)
	}
	root := sourceTree(t, nil)
	if err := os.Symlink("missing", filepath.Join(root, "mihomo", ".gitkeep")); err != nil {
		t.Fatal(err)
	}
	assertInvalidBuild(t, root, toolchain.Paths{}, "mihomo/.gitkeep", "regular file")
	root = sourceTree(t, nil)
	if err := os.Symlink("missing", filepath.Join(root, "README.md")); err != nil {
		t.Fatal(err)
	}
	assertInvalidBuild(t, root, toolchain.Paths{}, "README.md", "regular file")
	assertInvalidBuild(t, sourceTree(t, map[string]string{"other.md": "x"}), toolchain.Paths{}, "mihomo", "sing-box")
	assertInvalidBuild(t, t.TempDir(), toolchain.Paths{}, "mihomo", "sing-box")
}

func assertInvalidBuild(t *testing.T, root string, cores toolchain.Paths, path, want string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out")
	_, err := build(t.Context(), root, out, cores)
	if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), want) {
		t.Fatalf("expected %s error containing %q, got %v", path, want, err)
	}
	if _, err := os.Lstat(out); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed build left output: %v", err)
	}
}

func TestLockedNativeRules(t *testing.T) {
	if os.Getenv("NATIVE_INTEGRATION") != "1" {
		t.Skip("set NATIVE_INTEGRATION=1 to test locked binaries")
	}
	cores, err := prepareCores(t.Context(), "../toolchain.lock.yaml", "../.cache")
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out")
	n, err := build(t.Context(), "testdata", out, cores)
	if err != nil || n != 2 {
		t.Fatalf("build count=%d err=%v", n, err)
	}
	list, err := os.ReadFile("testdata/mihomo/apps.list")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(out, "mihomo/apps.list"))
	if err != nil || !bytes.Equal(got, list) {
		t.Fatalf("list round trip: %q, %v", got, err)
	}
	const readme = "# Usage\r\n\r\n订阅说明\n"
	root := sourceTree(t, map[string]string{"README.md": readme, "mihomo/apps.list": string(list)})
	single := filepath.Join(t.TempDir(), "single")
	if n, err := build(t.Context(), root, single, cores); err != nil || n != 1 {
		t.Fatalf("build with README count=%d err=%v", n, err)
	}
	if data, err := os.ReadFile(filepath.Join(single, "README.md")); err != nil || string(data) != readme {
		t.Fatalf("README round trip: %q, %v", data, err)
	}
	path := filepath.Join(out, "config.yaml")
	const provider = `rule-providers:
  apps:
    type: file
    behavior: classical
    format: text
    path: ./mihomo/apps.list
rules:
  - RULE-SET,apps,DIRECT
`
	if err := os.WriteFile(path, []byte(provider), 0o600); err != nil {
		t.Fatal(err)
	}
	if log, err := exec.CommandContext(t.Context(), cores.Mihomo, "-t", "-d", out, "-f", path).CombinedOutput(); err != nil {
		t.Fatalf("file provider: %v: %s", err, log)
	}
	srs := filepath.Join(out, "sing-box/apps.srs")
	decoded := filepath.Join(t.TempDir(), "apps.json")
	if log, err := exec.CommandContext(t.Context(), cores.SingBox, "rule-set", "decompile", "-o", decoded, srs).CombinedOutput(); err != nil {
		t.Fatalf("decompile: %v: %s", err, log)
	}
	raw, err := os.ReadFile(decoded)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct{ Rules []map[string]string }
	if err := json.Unmarshal(raw, &doc); err != nil || len(doc.Rules) != 1 || doc.Rules[0]["process_name"] != "curl" {
		t.Fatalf("process name round trip: %v: %s", err, raw)
	}

	mixed := sourceTree(t, map[string]string{"mihomo/apps.list": string(list) + "BAD-RULE,foo\n"})
	assertInvalidBuild(t, mixed, cores, "mihomo/apps.list", "line 4")
	for field, want := range map[string]string{
		`"process_name_wildcard":"*app*"`: "unknown field",
		`"process_path_regex":"("`:        "sing-box check",
	} {
		root := sourceTree(t, map[string]string{
			"mihomo/apps.list":   string(list),
			"sing-box/apps.json": `{"version":4,"rules":[{` + field + `}]}`,
		})
		assertInvalidBuild(t, root, cores, "sing-box/apps.json", want)
	}
}
