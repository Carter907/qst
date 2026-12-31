package graph

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoadReadable(t *testing.T) {
	const (
		valid  = "---\nscope: definition\n---\nText\n"
		broken = "---\nscope: [\n---\nText\n"
	)

	tests := []struct {
		name    string
		files   map[string]string
		guides  []string
		skipped map[string]string // path -> part of the error
	}{
		{
			name:   "guides in subfolders",
			files:  map[string]string{"A.md": valid, "sub/B.md": valid},
			guides: []string{"A", "B"},
		},
		{
			name:   "manifest that isn't valid YAML",
			files:  map[string]string{"manifest.yaml": "title: [\n", "A.md": valid},
			guides: []string{"A"},
		},
		{
			name:   "files that aren't guides",
			files:  map[string]string{"A.md": valid, "notes.txt": "x", ".hidden.md": "x", "public/P.md": "x", "quizzes/Q.md": "x"},
			guides: []string{"A"},
		},
		{
			name: "unusable frontmatter",
			files: map[string]string{
				"A.md":        valid,
				"Missing.md":  "Text\n",
				"Blank.md":    "",
				"Empty.md":    "---\n---\nText\n",
				"Unclosed.md": "---\nscope: definition\n",
				"Broken.md":   broken,
			},
			guides: []string{"A"},
			skipped: map[string]string{
				"Missing.md":  "invalid or missing YAML frontmatter",
				"Blank.md":    "invalid or missing YAML frontmatter",
				"Empty.md":    "invalid or missing YAML frontmatter",
				"Unclosed.md": "missing closing '---'",
				"Broken.md":   "invalid frontmatter",
			},
		},
		{
			name:   "readable guides with the same ID",
			files:  map[string]string{"A.md": valid, "x/Same.md": valid, "y/Same.md": valid, "z/Same.md": valid},
			guides: []string{"A"},
			skipped: map[string]string{
				"y/Same.md": "duplicate guide ID 'Same'",
				"z/Same.md": "duplicate guide ID 'Same'",
			},
		},
		{
			name:    "broken copy before a readable one",
			files:   map[string]string{"x/Same.md": broken, "y/Same.md": valid},
			guides:  []string{"Same"},
			skipped: map[string]string{"x/Same.md": "invalid frontmatter"},
		},
		{
			name:    "broken copy after a readable one",
			files:   map[string]string{"x/Same.md": valid, "y/Same.md": broken},
			guides:  []string{"Same"},
			skipped: map[string]string{"y/Same.md": "invalid frontmatter"},
		},
		{
			name:   "IDs that differ only by case",
			files:  map[string]string{"x/Case.md": valid, "y/case.md": valid},
			guides: []string{"Case", "case"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeGraph(t, tt.files)
			res, err := LoadReadable(dir)
			if err != nil {
				t.Fatalf("LoadReadable failed: %v", err)
			}
			if got := slices.Sorted(maps.Keys(res.Guides)); !slices.Equal(got, tt.guides) {
				t.Errorf("guides = %v, want %v", got, tt.guides)
			}
			if len(res.Skipped) != len(tt.skipped) {
				t.Errorf("skipped %d files, want %d: %v", len(res.Skipped), len(tt.skipped), res.Skipped)
			}
			for _, s := range res.Skipped {
				rel, err := filepath.Rel(dir, s.Path)
				if err != nil {
					t.Fatal(err)
				}
				want, ok := tt.skipped[filepath.ToSlash(rel)]
				if !ok || !strings.Contains(s.Err.Error(), want) || !strings.Contains(s.Err.Error(), s.Path) {
					t.Errorf("%s: unexpected error %q, want %q and the path", rel, s.Err, want)
				}
				if res.SkipReason(s.ID) == nil {
					t.Errorf("SkipReason(%q) = nil", s.ID)
				}
			}
		})
	}

	t.Run("newer format", func(t *testing.T) {
		manifest := fmt.Sprintf("format: %d\n", SupportedFormat+1)
		dir := writeGraph(t, map[string]string{"manifest.yaml": manifest, "A.md": valid})
		if _, err := LoadReadable(dir); err == nil || !strings.Contains(err.Error(), "this graph uses format") {
			t.Errorf("expected a format error, got %v", err)
		}
	})

	t.Run("no manifest", func(t *testing.T) {
		dir := writeGraph(t, map[string]string{"A.md": valid})
		if err := os.Remove(filepath.Join(dir, "manifest.yaml")); err != nil {
			t.Fatal(err)
		}
		if res, err := LoadReadable(dir); err != nil || len(res.Guides) != 1 {
			t.Errorf("expected one guide, got %+v and error %v", res, err)
		}
	})

	t.Run("missing folder", func(t *testing.T) {
		if _, err := LoadReadable(filepath.Join(t.TempDir(), "missing")); err == nil {
			t.Error("expected an error")
		}
	})

	t.Run("unknown ID has no skip reason", func(t *testing.T) {
		if err := new(ReadableGuides).SkipReason("A"); err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})
}

func TestLoadReadableSkipsUnreadableFile(t *testing.T) {
	dir := t.TempDir()
	// A link to nothing can't be read, whoever runs the test.
	if err := os.Symlink("nowhere", filepath.Join(dir, "Gone.md")); err != nil {
		t.Skipf("can't make a symlink: %v", err)
	}
	res, err := LoadReadable(dir)
	if err != nil {
		t.Fatalf("LoadReadable failed: %v", err)
	}
	if len(res.Guides) != 0 || res.SkipReason("Gone") == nil {
		t.Errorf("expected only a skipped file, got %+v", res)
	}
}
