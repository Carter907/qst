package graph

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLoadFullSymlinkedRoot(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for name, content := range map[string]string{
		"manifest.yaml": "title: Linked\nscopes: [definition]\n",
		"a.md":          "---\nscope: definition\n---\n# A\n",
		"sub/b.md":      "---\nscope: definition\n---\n# B\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	ws, err := LoadFull(link)
	if err != nil {
		t.Fatalf("LoadFull failed: %v", err)
	}
	if len(ws.Guides) != 2 {
		t.Fatalf("expected 2 guides, got %d", len(ws.Guides))
	}
	b := ws.Guides["b"]
	if want := filepath.Join(link, "sub", "b.md"); b.Path != want {
		t.Errorf("expected path under the link %s, got %s", want, b.Path)
	}
	if b.FolderPath != "sub" {
		t.Errorf("expected folder path sub, got %q", b.FolderPath)
	}

	scan, err := scanGraphDir(link)
	if err != nil {
		t.Fatalf("scanGraphDir failed: %v", err)
	}
	if !slices.Equal(scan.Folders, []string{"sub"}) {
		t.Errorf("expected folders [sub], got %v", scan.Folders)
	}
}

// Another command's temporary file can disappear while a graph is being listed.
func TestWalkDirSkipsFilesThatDisappear(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.md", "b.md", "c/d.md", "e.md"} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var visited []string
	err := WalkDir(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		visited = append(visited, info.Name())
		if info.Name() == "a.md" {
			return errors.Join(os.Remove(filepath.Join(dir, "b.md")), os.RemoveAll(filepath.Join(dir, "c")))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{filepath.Base(dir), "a.md", "e.md"}; !slices.Equal(visited, want) {
		t.Errorf("visited %v, want %v", visited, want)
	}

	missing := filepath.Join(dir, "missing")
	err = WalkDir(missing, func(_ string, _ os.FileInfo, err error) error { return err })
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing root gave %v", err)
	}
}
