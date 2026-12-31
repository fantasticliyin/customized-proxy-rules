// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func testGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, data)
	}
	return strings.TrimSpace(string(data))
}

func TestPublishNativeSnapshot(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	repo, remote, out := t.TempDir(), t.TempDir(), t.TempDir()
	git := func(dir string, args ...string) string {
		t.Helper()
		return testGit(t, dir, args...)
	}
	write := func(root, name, data string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	git(remote, "init", "--bare", "-b", "main")
	git(repo, "init", "-b", "main")
	git(repo, "config", "user.name", "test")
	git(repo, "config", "user.email", "test@example.org")
	git(repo, "remote", "add", "origin", remote)
	write(repo, "rules/native/mihomo/apps.list", "PROCESS-NAME,curl")
	git(repo, "add", ".")
	git(repo, "commit", "-m", "source")
	source := git(repo, "rev-parse", "HEAD")
	git(repo, "push", "origin", "HEAD:main", "HEAD:refs/heads/release", "HEAD:refs/tags/test")
	refs := func() string { return git(remote, "show-ref") }
	target := func() string { return git(remote, "rev-parse", nativeRef) }
	publishOK := func(dir string) {
		t.Helper()
		if err := publish(t.Context(), repo, dir, source); err != nil {
			t.Fatal(err)
		}
	}
	before := refs()
	publishOK(out)
	if refs() != before {
		t.Fatal("empty input created a branch")
	}

	write(out, "mihomo/apps.list", "PROCESS-NAME,curl\r\n")
	write(out, "sing-box/apps.srs", "binary\x00")
	write(repo, "rules/native/mihomo/draft.list", "draft")
	if err := publish(t.Context(), repo, out, source); err == nil || !strings.Contains(err.Error(), "uncommitted") || refs() != before {
		t.Fatalf("untracked inputs must prevent publication: %v", err)
	}
	if err := os.Remove(filepath.Join(repo, "rules/native/mihomo/draft.list")); err != nil {
		t.Fatal(err)
	}
	publishOK(out)
	first := target()
	if files := git(remote, "ls-tree", "--name-only", "-r", nativeRef); files != "mihomo/apps.list\nsing-box/apps.srs" {
		t.Fatalf("unexpected output: %q", files)
	}
	if git(remote, "rev-list", "--count", first) != "1" || !strings.Contains(git(remote, "log", "-1", "--format=%s", first), source) {
		t.Fatal("initial snapshot must be an independent root recording source SHA")
	}
	publishOK(out)
	publishOK(t.TempDir())
	if target() != first {
		t.Fatal("identical and empty outputs must preserve the current commit")
	}
	// Change main without affecting the inputs of this build.
	write(repo, "README.md", "docs")
	git(repo, "add", ".")
	git(repo, "commit", "-m", "docs")
	git(repo, "push", "origin", "main")
	git(repo, "switch", "--detach", source)
	if err := os.Remove(filepath.Join(out, "sing-box/apps.srs")); err != nil {
		t.Fatal(err)
	}
	write(out, "mihomo/apps.list", "PROCESS-NAME,curl2")
	publishOK(out)
	second := target()
	if git(remote, "rev-parse", second+"^") != first ||
		git(remote, "ls-tree", "-r", "--name-only", second) != "mihomo/apps.list" ||
		git(remote, "show", second+":mihomo/apps.list") != "PROCESS-NAME,curl2" {
		t.Fatal("single-core update did not replace previous output")
	}
	if git(repo, "status", "--porcelain") != "" || git(remote, "rev-parse", "release") != source ||
		git(remote, "rev-parse", "test") != source || git(remote, "rev-parse", "main") != git(repo, "rev-parse", "main") {
		t.Fatal("publication modified unrelated refs or the checkout")
	}

	// Race a competing writer between the push advertisement and update.
	write(out, "mihomo/apps.list", "PROCESS-NAME,curl3")
	hook := filepath.Join(repo, ".git/hooks/pre-push")
	t.Setenv("TEST_REMOTE", remote)
	write(repo, ".git/hooks/pre-push", "#!/bin/sh\nunset GIT_DIR GIT_WORK_TREE\ngit -C \"$TEST_REMOTE\" update-ref "+nativeRef+" "+first+" "+second+"\n")
	if err := os.Chmod(hook, 0755); err != nil {
		t.Fatal(err)
	}
	if err := publish(t.Context(), repo, out, source); err == nil || target() != first {
		t.Fatalf("concurrent update lost: %v", err)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	git(repo, "switch", "main")
	write(repo, "rules/native/mihomo/apps.list", "PROCESS-NAME,updated")
	git(repo, "commit", "-am", "new rules")
	git(repo, "push", "origin", "main")
	git(repo, "switch", "--detach", source)
	before = refs()
	if err := publish(t.Context(), repo, out, source); err == nil || !strings.Contains(err.Error(), "native inputs changed") || refs() != before {
		t.Fatalf("expected stale publication to fail: %v", err)
	}
}
