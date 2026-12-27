package cmd

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Carter907/qst/internal/graph"
)

func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := make(map[string]string)
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		files[path] = string(content)
		return err
	})
	if err != nil {
		t.Fatalf("failed to read %s: %v", dir, err)
	}
	return files
}

func TestCommandsRefuseNewerFormat(t *testing.T) {
	dir := setupTestGraph(t)
	for _, args := range [][]string{
		{"link", "Def 2", "--prereq", "Def 1", "-d", dir},
		{"link", "Desc 1", "--subguide", "Def 1", "--segment", "3", "-d", dir},
		{"tour", "create", "Tour", "-d", dir},
		{"tour", "add", "Tour", "Def 1", "-d", dir},
	} {
		if out, err := executeCommand(args...); err != nil {
			t.Fatalf("%v failed: %v\n%s", args, err, out)
		}
	}
	newer := fmt.Sprintf("format: %d", graph.SupportedFormat+1)
	manifestPath := filepath.Join(dir, "manifest.yaml")
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("failed to read manifest: %v", err)
	}
	if err := os.WriteFile(manifestPath, append([]byte(newer+"\n"), manifest...), 0o644); err != nil {
		t.Fatalf("failed to write manifest: %v", err)
	}
	before := readTree(t, dir)
	outside := t.TempDir()

	for _, args := range [][]string{
		{"add", "New Guide", "--scope", "definition", "-d", dir},
		{"build", dir, "-o", filepath.Join(outside, "site")},
		{"coverage", "Desc 1", "-d", dir},
		{"delete", "Def 1", "-d", dir},
		{"delete", "Def 1", "--dry-run", "-d", dir},
		{"form", dir, "-o", filepath.Join(outside, "graph.kng")},
		{"format", "-d", dir},
		{"inspect", "Def 1", "-d", dir},
		{"link", "Def 1", "--prereq", "Def 2", "-d", dir},
		{"list", dir},
		{"path", "Def 2", "-d", dir},
		{"rename", "Def 1", "Renamed", "-d", dir},
		{"stats", dir},
		{"tag", "add", "Def 1", "extra", "-d", dir},
		{"tag", "list", "-d", dir},
		{"tag", "remove", "Def 1", "basic", "-d", dir},
		{"tour", "add", "Tour", "Def 2", "-d", dir},
		{"tour", "create", "Another", "-d", dir},
		{"tour", "delete", "Tour", "-d", dir},
		{"tour", "list", "-d", dir},
		{"tour", "remove", "Tour", "Def 1", "-d", dir},
		{"unlink", "Def 2", "--prereq", "Def 1", "-d", dir},
		{"unlink", "Desc 1", "--subguide", "Def 1", "-d", dir},
		{"validate", dir},
		{"view", dir},
	} {
		t.Run(strings.Join(args[:2], " "), func(t *testing.T) {
			out, code, _ := executeCommandWithExit(args...)
			if code == 0 || !strings.Contains(out, "this graph uses "+strings.Replace(newer, ":", "", 1)) {
				t.Errorf("%v: expected a format error, got code %d:\n%s", args, code, out)
			}
			if !maps.Equal(before, readTree(t, dir)) {
				t.Fatalf("%v changed the graph", args)
			}
		})
	}
	if leftovers := readTree(t, outside); len(leftovers) != 0 {
		t.Errorf("expected no output files, got %v", leftovers)
	}
}

func TestNewWritesFormat(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "graph")
	if out, err := executeCommand("new", dir); err != nil {
		t.Fatalf("new failed: %v\n%s", err, out)
	}
	manifest, err := os.ReadFile(filepath.Join(dir, "manifest.yaml"))
	if err != nil {
		t.Fatalf("failed to read manifest: %v", err)
	}
	if !strings.HasPrefix(string(manifest), "format: 1\n") {
		t.Errorf("expected a new manifest to start with its format, got:\n%s", manifest)
	}
}
