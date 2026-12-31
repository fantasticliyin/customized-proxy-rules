// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestNativeWorkflowInputs(t *testing.T) {
	data, err := os.ReadFile("../../../.github/workflows/native-rules.yml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		On struct {
			Push struct {
				Branches []string
				Paths    []string
			}
		}
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	push := workflow.On.Push
	if !slices.Equal(push.Branches, []string{"main"}) {
		t.Fatalf("unexpected push branches %v", push.Branches)
	}
	want := slices.Clone(nativeInputs)
	for i, path := range want {
		info, err := os.Stat(filepath.Join("../../..", path))
		if err != nil {
			t.Fatal(err)
		}
		if info.IsDir() {
			want[i] += "/**"
		}
	}
	slices.Sort(want)
	slices.Sort(push.Paths)
	if !slices.Equal(push.Paths, want) {
		t.Fatalf("workflow inputs %v differ from stale-build check %v", push.Paths, want)
	}
}

func TestNativeEndToEnd(t *testing.T) {
	if os.Getenv("NATIVE_INTEGRATION") != "1" {
		t.Skip("set NATIVE_INTEGRATION=1 to test with locked cores")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	repo, remote := t.TempDir(), t.TempDir()
	testGit(t, remote, "init", "--bare", "-b", "main")
	testGit(t, repo, "init", "-b", "main")
	testGit(t, repo, "remote", "add", "origin", remote)
	module := filepath.Join(repo, "tools/rule-patcher")
	if err := os.MkdirAll(module, 0o755); err != nil {
		t.Fatal(err)
	}
	cache, err := filepath.Abs("../.cache")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cache, filepath.Join(module, ".cache")); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(repo, "rules/native"), os.DirFS("testdata")); err != nil {
		t.Fatal(err)
	}
	lock, err := os.ReadFile("../toolchain.lock.yaml")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(module)
	if err := os.WriteFile("toolchain.lock.yaml", lock, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("../../rules/native/README.md", []byte("# Usage\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, core := range []string{"mihomo", "sing-box"} {
		if err := os.WriteFile(filepath.Join("../../rules/native", core, ".gitkeep"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pushInputs := func() string {
		t.Helper()
		testGit(t, repo, "add", "rules", "tools/rule-patcher/toolchain.lock.yaml")
		testGit(t, repo, "-c", "user.name=test", "-c", "user.email=test@example.org", "commit", "-m", "inputs")
		testGit(t, repo, "push", "origin", "main")
		return testGit(t, repo, "rev-parse", "HEAD")
	}
	sha := pushInputs()
	if err := run(t.Context(), sha); err != nil {
		t.Fatal(err)
	}
	files := testGit(t, remote, "ls-tree", "--name-only", "-r", nativeRef)
	if files != "README.md\nmihomo/apps.list\nsing-box/apps.srs" {
		t.Fatalf("unexpected published tree %q", files)
	}
	if testGit(t, remote, "show", nativeRef+":README.md") != "# Usage" {
		t.Fatal("published README differs from source")
	}
	before := testGit(t, remote, "show-ref")
	if err := os.WriteFile("../../rules/native/sing-box/apps.json", []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), sha); err == nil || !strings.Contains(err.Error(), "sing-box/apps.json") {
		t.Fatalf("expected failed validation, got %v", err)
	}
	if testGit(t, remote, "show-ref") != before {
		t.Fatal("failed build modified remote refs")
	}
	if err := os.Remove("../../rules/native/sing-box/apps.json"); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), pushInputs()); err != nil {
		t.Fatal(err)
	}
	if files := testGit(t, remote, "ls-tree", "--name-only", "-r", nativeRef); files != "README.md\nmihomo/apps.list" {
		t.Fatalf("unexpected single-core snapshot %q", files)
	}
	if err := os.Remove("../../rules/native/mihomo/apps.list"); err != nil {
		t.Fatal(err)
	}
	sha = pushInputs()
	before = testGit(t, remote, "show-ref")
	if err := run(t.Context(), sha); err != nil {
		t.Fatal(err)
	}
	if testGit(t, remote, "show-ref") != before {
		t.Fatal("removing all sources modified the previous snapshot")
	}
}
