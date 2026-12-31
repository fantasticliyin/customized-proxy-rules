// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const nativeRef = "refs/heads/native-rules"

var nativeInputs = []string{
	"rules/native",
	"tools/rule-patcher/native",
	"tools/rule-patcher/internal/config",
	"tools/rule-patcher/internal/rulescsv",
	"tools/rule-patcher/internal/toolchain",
	"tools/rule-patcher/toolchain.lock.yaml",
	"tools/rule-patcher/go.mod",
	"tools/rule-patcher/go.sum",
	".github/workflows/native-rules.yml",
}

// publish stages the complete validated output in a fresh index. This keeps
// deletions in sync without ever checking out the publication branch.
func publish(ctx context.Context, repo, out, sourceSHA string) error {
	tmp, err := os.MkdirTemp("", "native-index-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	index := ""
	git := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = repo
		if index != "" {
			cmd.Env = append(cmd.Environ(), "GIT_INDEX_FILE="+index)
		}
		data, err := cmd.Output()
		if exit, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git %s: %w: %s", args[0], err, exit.Stderr)
		}
		return strings.TrimSpace(string(data)), err
	}
	heads := func() (map[string]string, error) {
		data, err := git("ls-remote", "--heads", "origin", "refs/heads/main", nativeRef)
		if err != nil {
			return nil, err
		}
		refs := make(map[string]string)
		for _, line := range strings.Split(data, "\n") {
			sha, ref, ok := strings.Cut(line, "\t")
			if !ok || sha == "" {
				return nil, fmt.Errorf("invalid remote head %q", line)
			}
			refs[ref] = sha
		}
		return refs, nil
	}

	head, err := git("rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if head != sourceSHA {
		return fmt.Errorf("checkout %s differs from build source %s", head, sourceSHA)
	}
	status, err := git(append([]string{"status", "--porcelain", "--untracked-files=all", "--ignored", "--"}, nativeInputs...)...)
	if err != nil {
		return err
	}
	if status != "" {
		return fmt.Errorf("uncommitted native inputs: %s", status)
	}
	index = filepath.Join(tmp, "index")
	if _, err := git("-c", "core.autocrlf=false", "--work-tree="+out, "add", "--force", "--all"); err != nil {
		return err
	}
	files, err := git("ls-files")
	if err != nil || files == "" {
		return err
	}
	tree, err := git("write-tree")
	if err != nil {
		return err
	}
	index = ""
	remote, err := heads()
	if err != nil {
		return err
	}
	main, old := remote["refs/heads/main"], remote[nativeRef]
	if main == "" {
		return fmt.Errorf("origin has no main branch")
	}
	fetch := []string{"fetch", "--no-tags", "--no-write-fetch-head", "origin", main}
	if old != "" {
		fetch = append(fetch, old)
	}
	if _, err := git(fetch...); err != nil {
		return err
	}
	// An unrelated push to main while we built should not block publication.
	diff, err := git(append([]string{"diff", "--name-only", sourceSHA, main, "--"}, nativeInputs...)...)
	if err != nil {
		return err
	}
	if diff != "" {
		return fmt.Errorf("native inputs changed on main since %s: %s", sourceSHA, diff)
	}
	commit := []string{"-c", "user.name=github-actions", "-c", "user.email=41898282+github-actions[bot]@users.noreply.github.com",
		"commit-tree", tree, "-m", "Publish native rules from " + sourceSHA}
	if old != "" {
		oldTree, err := git("rev-parse", old+"^{tree}")
		if err != nil || oldTree == tree {
			return err
		}
		commit = append(commit, "-p", old)
	}
	next, err := git(commit...)
	if err != nil {
		return err
	}
	_, pushErr := git("push", "--no-follow-tags", "--force-with-lease="+nativeRef+":"+old, "origin", next+":"+nativeRef)
	// A lost acknowledgement can leave a successful update on the server.
	current, err := heads()
	if err != nil {
		return fmt.Errorf("verify %s at %s: %w", nativeRef, next, err)
	}
	if current[nativeRef] == next {
		return nil
	}
	if pushErr != nil {
		return pushErr
	}
	return fmt.Errorf("%s changed after push: expected %s, found %s", nativeRef, next, current[nativeRef])
}
