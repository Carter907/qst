package graph

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeStudyGraph creates a graph with the guides "Old Name" and "Old Name 2" and the given files.
func writeStudyGraph(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := writeFormatGraph(t, "manifest.yaml", "title: Test\nscopes: [definition]\n")
	all := map[string]string{
		"Old Name.md":   "---\nscope: definition\n---\nText.\n",
		"Old Name 2.md": "---\nscope: definition\nprerequisites: [Old Name]\n---\nText.\n",
	}
	maps.Copy(all, files)
	for name, content := range all {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func readStudyGraph(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := make(map[string]string)
	err := fs.WalkDir(os.DirFS(dir), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		content, err := os.ReadFile(filepath.Join(dir, name))
		files[name] = string(content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestRenameUpdatesStudyFiles(t *testing.T) {
	// Every NAME is a reference to the guide. The rest must stay exactly as it is.
	files := map[string]string{
		"items.yaml": "# My questions\nitems:\n    - id: a   # first\n      guide_id: NAME\n      prompt: 'About Old Name'\n" +
			"    - {id: é, guide_id: NAME, tags: [Old Name]}\n    - id: c\n      guide_id: Old Name 2\n",
		"quizzes/one.yaml":        "title: Old Name\nrelated_guides: [Old Name 2, NAME, Other]\nitems:\n- id: q\n  guide_id: NAME\n",
		"quizzes/unit/two.yml":    "related_guides:\r\n  - NAME # why\r\n",
		"curriculums/course.yaml": "units:\n  - id: u\n    title: Old Name\n    guides:\n      - NAME\n      - {id: NAME, optional: true}\n      - Old Name 2\n",
		"quizzes/.draft.yaml":     "related_guides: [Old Name]\n",
		"notes.yaml":              "related_guides: [Old Name]\n",
	}
	fill := func(guide string) map[string]string {
		filled := make(map[string]string)
		for name, content := range files {
			filled[name] = strings.ReplaceAll(content, "NAME", guide)
		}
		return filled
	}

	tests := []struct{ name, newID, oldYAML, newYAML string }{
		{"plain", "New Name", "Old Name", "New Name"},
		{"single quoted", "It's New", "'Old Name'", "'It''s New'"},
		{"double quoted", `A "B" & C`, `"Old Name"`, `"A \"B\" & C"`},
		{"new name needs quotes", "New, [Name]: #1", "Old Name", "'New, [Name]: #1'"},
		{"new name looks like a number", "42", "Old Name", "'42'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeStudyGraph(t, fill(tt.oldYAML))
			count, err := RenameGuide(dir, "Old Name", tt.newID)
			if err != nil {
				t.Fatal(err)
			}
			if want := 7 + 1; count != want { // the study files, and one prerequisite
				t.Errorf("count = %d, want %d", count, want)
			}
			got := readStudyGraph(t, dir)
			for name, want := range fill(tt.newYAML) {
				if got[name] != want {
					t.Errorf("%s:\n%s\nwant:\n%s", name, got[name], want)
				}
			}
		})
	}
}

func TestRenameChangesNothingIfAStudyFileFails(t *testing.T) {
	for name, content := range map[string]string{
		"items.yaml":              "items: [unclosed\n",
		"quizzes/one.yaml":        "related_guides: [Old Name\n",
		"curriculums/course.yaml": "units: {\n",
		// The name can be read here, but not changed in place.
		"quizzes/folded.yaml": "related_guides:\n  - >-\n    Old\n    Name\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeStudyGraph(t, map[string]string{"quizzes/a.yaml": "related_guides: [Old Name]\n", name: content})
			before := readStudyGraph(t, dir)
			if _, err := RenameGuide(dir, "Old Name", "New Name"); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("expected an error naming %s, got: %v", name, err)
			}
			if after := readStudyGraph(t, dir); !maps.Equal(before, after) {
				t.Errorf("files changed: %v", after)
			}
		})
	}
}

// Quest should pass this too. See "Study Files" in docs/format.md.
func TestRenameSampleGraph(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/rename/before")); err != nil {
		t.Fatal(err)
	}
	if _, err := RenameGuide(dir, "Boiling", "Boiling Point"); err != nil {
		t.Fatal(err)
	}
	got, want := readStudyGraph(t, dir), readStudyGraph(t, "testdata/rename/after")
	for name := range want {
		if got[name] != want[name] {
			t.Errorf("%s:\n%s\nwant:\n%s", name, got[name], want[name])
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d files, want %d", len(got), len(want))
	}
}
