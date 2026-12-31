// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/liyin/customized-proxy-rules/tools/rule-patcher/internal/rulescsv"
	"github.com/liyin/customized-proxy-rules/tools/rule-patcher/internal/toolchain"
)

// build installs a complete snapshot only after both cores have succeeded.
// Empty inputs leave out absent, so there is no empty tree to publish.
func build(ctx context.Context, root, out string, tools toolchain.Paths) (int, error) {
	if _, err := os.Lstat(out); !errors.Is(err, os.ErrNotExist) {
		return 0, fmt.Errorf("output must be a new directory: %s", out)
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() {
		return 0, fmt.Errorf("expected source directory %s", root)
	}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return 0, err
	}
	// ReadDir sorts README.md before the two lowercase core directories.
	hasReadme := len(dirs) > 0 && dirs[0].Name() == "README.md"
	if hasReadme {
		if !dirs[0].Type().IsRegular() {
			return 0, errors.New("README.md must be a regular file")
		}
		dirs = dirs[1:]
	}
	if len(dirs) != 2 || dirs[0].Name() != "mihomo" || dirs[1].Name() != "sing-box" {
		return 0, fmt.Errorf("%s must contain only the mihomo and sing-box directories and optional README.md", root)
	}
	temp, err := os.MkdirTemp(filepath.Dir(out), ".native-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(temp)
	stage := filepath.Join(temp, "snapshot")
	count := 0
	for _, dir := range dirs {
		core := dir.Name()
		if !dir.IsDir() {
			return 0, fmt.Errorf("%s must be a directory", core)
		}
		entries, err := os.ReadDir(filepath.Join(root, core))
		if err != nil {
			return 0, err
		}
		ext := ".list"
		if core == "sing-box" {
			ext = ".json"
		}
		for _, entry := range entries {
			name := entry.Name()
			rel := filepath.Join(core, name)
			info, err := entry.Info()
			if err != nil || !info.Mode().IsRegular() {
				return 0, fmt.Errorf("%s must be a regular file", rel)
			}
			if name == ".gitkeep" {
				continue
			}
			topic, ok := strings.CutSuffix(name, ext)
			if !ok || rulescsv.ValidateCategory(topic) != nil {
				return 0, fmt.Errorf("%s: expected lowercase topic and %s extension", rel, ext)
			}
			if info.Size() == 0 || info.Size() > 16<<20 {
				return 0, fmt.Errorf("%s: expected 1 byte to 16 MiB", rel)
			}
			if err := os.MkdirAll(filepath.Join(stage, core), 0o755); err != nil {
				return 0, err
			}
			src := filepath.Join(root, rel)
			if core == "mihomo" {
				err = buildList(ctx, tools.Mihomo, temp, src, filepath.Join(stage, rel))
			} else {
				err = buildSRS(ctx, tools.SingBox, temp, src, filepath.Join(stage, core, topic+".srs"))
			}
			if err != nil {
				return 0, fmt.Errorf("%s: %w", rel, err)
			}
			count++
		}
	}
	if count == 0 {
		return 0, nil
	}
	if hasReadme {
		data, err := os.ReadFile(filepath.Join(root, "README.md"))
		if err != nil {
			return 0, err
		}
		if err := os.WriteFile(filepath.Join(stage, "README.md"), data, 0o644); err != nil {
			return 0, err
		}
	}
	if err := os.Rename(stage, out); err != nil {
		return 0, err
	}
	return count, nil
}

func buildList(ctx context.Context, binary, temp, src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if !utf8.Valid(data) {
		return errors.New("invalid UTF-8")
	}
	lines := strings.Split(string(data), "\n")
	var payload []string
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		if _, value, ok := strings.Cut(line, ","); !ok || strings.TrimSpace(value) == "" {
			return fmt.Errorf("line %d: missing rule payload", i+1)
		}
		payload = append(payload, line)
	}
	if len(payload) == 0 {
		return errors.New("no classical rules")
	}
	// File providers are loaded lazily. Inline forces parsing in test mode,
	// where a rejected classical row produces a warning and exit status 0.
	config := map[string]any{
		"rule-providers": map[string]any{"native": map[string]any{
			"type": "inline", "behavior": "classical", "format": "text", "payload": payload,
		}},
		"rules": []string{"RULE-SET,native,DIRECT"},
	}
	path := filepath.Join(temp, "mihomo.json")
	if err := writeConfig(path, config); err != nil {
		return err
	}
	log, err := exec.CommandContext(ctx, binary, "-t", "-d", temp, "-f", path).CombinedOutput()
	if err != nil {
		return fmt.Errorf("mihomo: %w: %s", err, log)
	}
	if bytes.Contains(log, []byte("level=warning")) || bytes.Contains(log, []byte("level=error")) ||
		!bytes.Contains(log, []byte("test is successful")) {
		if _, detail, ok := strings.Cut(string(log), "parse classical rule ["); ok {
			for i, line := range lines {
				if strings.HasPrefix(detail, strings.TrimSpace(line)+"] error") {
					return fmt.Errorf("line %d: %s", i+1, log)
				}
			}
		}
		return fmt.Errorf("mihomo validation failed: %s", log)
	}
	return os.WriteFile(dst, data, 0o644)
}

func buildSRS(ctx context.Context, binary, temp, src, dst string) error {
	if err := checkRules(src); err != nil {
		return err
	}
	decoded := filepath.Join(temp, filepath.Base(dst)+".json")
	for _, step := range []struct{ action, in, out string }{
		{"compile", src, dst}, {"decompile", dst, decoded},
	} {
		cmd := exec.CommandContext(ctx, binary, "rule-set", step.action, "--output", step.out, step.in)
		if log, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("sing-box %s: %w: %s", step.action, err, log)
		}
	}
	if err := checkRules(decoded); err != nil {
		return fmt.Errorf("decompiled SRS: %w", err)
	}
	// Compilation can preserve malformed regexes. Load the binary in the
	// router as well to exercise the actual matcher constructors.
	config := map[string]any{"route": map[string]any{
		"rule_set": []map[string]string{{"type": "local", "tag": "native", "format": "binary", "path": dst}},
		"rules":    []map[string]string{{"rule_set": "native", "action": "reject"}},
	}}
	path := filepath.Join(temp, "sing-box.json")
	if err := writeConfig(path, config); err != nil {
		return err
	}
	if log, err := exec.CommandContext(ctx, binary, "check", "-c", path).CombinedOutput(); err != nil {
		return fmt.Errorf("sing-box check: %w: %s", err, log)
	}
	return nil
}

func checkRules(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !utf8.Valid(data) {
		return errors.New("invalid UTF-8")
	}
	var doc struct {
		Rules []map[string]json.RawMessage `json:"rules"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}
	if len(doc.Rules) == 0 {
		return errors.New("empty rules array")
	}
	for i, rule := range doc.Rules {
		if len(rule) == 0 {
			return fmt.Errorf("empty rules[%d]", i)
		}
	}
	return nil
}

func writeConfig(path string, config map[string]any) error {
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
