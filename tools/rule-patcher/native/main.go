// SPDX-License-Identifier: GPL-3.0-only
// Command native validates the repository's native rule sets and optionally publishes them.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/liyin/customized-proxy-rules/tools/rule-patcher/internal/config"
	"github.com/liyin/customized-proxy-rules/tools/rule-patcher/internal/toolchain"
)

func main() {
	source := flag.String("publish-sha", "", "publish the validated snapshot for this main commit to origin/native-rules")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(context.Background(), *source); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func prepareCores(ctx context.Context, lockPath, cacheDir string) (toolchain.Paths, error) {
	lock, err := config.LoadToolchain(lockPath)
	if err != nil {
		return toolchain.Paths{}, err
	}
	return toolchain.PrepareCores(ctx, lock, cacheDir)
}

func run(ctx context.Context, source string) error {
	repo, err := filepath.Abs("../..")
	if err != nil {
		return err
	}
	tools, err := prepareCores(ctx, "toolchain.lock.yaml", ".cache")
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "native-rules-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	out := filepath.Join(tmp, "snapshot")
	count, err := build(ctx, filepath.Join(repo, "rules", "native"), out, tools)
	if err != nil {
		return err
	}
	if count == 0 {
		fmt.Println("No native rules. Skipping publication and keeping any existing snapshot.")
		return nil
	}
	fmt.Printf("Validated %d native rule sets.\n", count)
	if source == "" {
		return nil
	}
	return publish(ctx, repo, out, source)
}
