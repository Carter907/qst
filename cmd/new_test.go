package cmd

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewKeepsExistingManifest(t *testing.T) {
	for _, filename := range []string{"manifest.yaml", "quest.yaml"} {
		t.Run(filename, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, filename), []byte("title: Mine\nscopes: [definition]\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			before := readTree(t, dir)

			out, exitCode, _ := executeCommandWithExit("new", dir)
			if exitCode != 0 || !strings.Contains(out, filename+" already exists") {
				t.Errorf("expected a notice about %s, got exitCode=%d: %s", filename, exitCode, out)
			}
			if after := readTree(t, dir); !maps.Equal(before, after) {
				t.Errorf("files changed: %v", after)
			}
		})
	}
}

func TestNewWritesTheseFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Graph")
	if _, err := executeCommand("new", dir, "--starter", "--strict-coverage"); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		filepath.Join(dir, "manifest.yaml"): `format: 1
title: Your New Knowledge
description: What can you say about this knowledge?
scopes:
  - definition
  - description
  - explanation
  - lesson
relaxed_subguides: false
strict_coverage: true
require_subguides: true
tours: []
`,
		filepath.Join(dir, "starter.md"): `---
prerequisites: []
sub_guides: []
scope: definition
tags:
    - example
---

## Starter Guide

This is an example guide. Replace this content with your own knowledge!
`,
	}
	if got := readTree(t, dir); !maps.Equal(got, want) {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}
