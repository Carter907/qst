package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestReadCommandsSkipInvalidGuides(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"manifest.yaml": "title: T\nscopes: [definition]\ntours: []\n",
		"Good.md":       "---\nscope: definition\n---\nText\n",
		"Notes.md":      "No frontmatter\n",
		"Broken.md":     "---\nscope: [\n---\n",
	})
	const warning = "warning: skipped 2 invalid guide(s); run 'qst validate' for details\n"

	for _, args := range [][]string{
		{"list", dir},
		{"inspect", "Good", "-d", dir},
		{"coverage", "Good", "-d", dir},
		{"stats", dir},
		{"path", "-d", dir},
		{"view", dir},
	} {
		t.Run(args[0], func(t *testing.T) {
			out, code, err := executeCommandWithExit(args...)
			if err != nil || code != 0 {
				t.Fatalf("exit code %d, err: %v, out: %s", code, err, out)
			}
			if !strings.Contains(out, warning) || !strings.Contains(out, "Good") {
				t.Errorf("expected the warning and the readable guide, got:\n%s", out)
			}
			if strings.Contains(out, "Notes") || strings.Contains(out, "Broken") {
				t.Errorf("expected the invalid guides to be left out, got:\n%s", out)
			}
		})
	}

	for _, args := range [][]string{
		{"inspect", "Notes", "-d", dir},
		{"path", "Notes", "-d", dir},
		{"view", dir, "-g", "Notes"},
	} {
		out, code, _ := executeCommandWithExit(args...)
		if code != 1 || !strings.Contains(out, "invalid or missing YAML frontmatter") {
			t.Errorf("%s: expected the reason the guide was skipped, got code %d:\n%s", args[0], code, out)
		}
	}
}

func TestStatsListsUnlinkedGuides(t *testing.T) {
	const guide = "---\nscope: definition\n---\nText\n"
	dir := writeFiles(t, map[string]string{
		"manifest.yaml": "title: T\nscopes: [definition]\ntours:\n  - name: Tour\n    guides: [Toured]\n",
		"Zebra.md":      "---\nscope: zoo\nprerequisites: [Missing]\n---\nText\n",
		"Apple.md":      "---\nscope: fruit\n---\nText\n",
		"Toured.md":     guide,
		"Needed.md":     guide,
		"User.md":       "---\nscope: definition\nprerequisites: [Needed]\n---\nText\n",
	})
	out, code, err := executeCommandWithExit("stats", dir)
	if err != nil || code != 0 {
		t.Fatalf("exit code %d, err: %v, out: %s", code, err, out)
	}
	for _, want := range []string{
		"  Prerequisite Edges:    1\n",
		"  Orphaned Guides:       2\n    • Apple\n    • Zebra\n\nScope Distribution:\n",
		"  • fruit:               1 ( 20.0%)\n  • zoo:                 1 ( 20.0%)\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in:\n%s", want, out)
		}
	}
}

func TestInspectShowsSegmentLines(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"manifest.yaml": "title: T\nscopes: [definition, explanation]\ntours: []\n",
		"Parent.md": "---\nscope: explanation\nsub_guides:\n" +
			"  - guide: Whole\n" +
			"  - {guide: Lines, segment: '5-6, 1'}\n" +
			"  - {guide: Mixed, segment: '6, @part'}\n" +
			"  - {guide: Lost, segment: '@nowhere'}\n" +
			"---\n# Title\n<!-- @part -->\nOne\nTwo\n<!-- /@part -->\nEnd\n",
	})
	out, code, err := executeCommandWithExit("inspect", "Parent", "-d", dir)
	if err != nil || code != 0 {
		t.Fatalf("exit code %d, err: %v, out: %s", code, err, out)
	}
	for _, want := range []string{
		"segment: all\n",
		"segment: 5-6, 1\n",
		"segment: 6, @part (L2-5, L6)\n",
		"segment: @nowhere\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in:\n%s", want, out)
		}
	}
}

func TestPathJSON(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"manifest.yaml": "title: T\nscopes: [definition, explanation]\ntours: []\n",
		"Loop.md":       "---\nscope: definition\n---\nText\n",
		"Program.md":    "---\nscope: explanation\nsub_guides:\n  - {guide: Loop, segment: '2'}\n---\nOne\nTwo\n",
	})
	out, code, err := executeCommandWithExit("path", "Program", "-d", dir, "--format", "json")
	if err != nil || code != 0 {
		t.Fatalf("exit code %d, err: %v, out: %s", code, err, out)
	}
	want := `{
  "target": "Program",
  "steps": [
    {
      "index": 1,
      "guide_id": "Loop",
      "scope": "definition",
      "scope_level": 1,
      "segment_start": 2,
      "required_by": [
        "Program"
      ]
    },
    {
      "index": 2,
      "guide_id": "Program",
      "scope": "explanation",
      "scope_level": 2,
      "dependencies": [
        "Loop"
      ]
    }
  ],
  "scopes": [
    {
      "scope": "definition",
      "scope_level": 1,
      "guides": [
        {
          "index": 1,
          "guide_id": "Loop",
          "scope": "definition",
          "scope_level": 1,
          "segment_start": 2,
          "required_by": [
            "Program"
          ]
        }
      ]
    },
    {
      "scope": "explanation",
      "scope_level": 2,
      "guides": [
        {
          "index": 2,
          "guide_id": "Program",
          "scope": "explanation",
          "scope_level": 2,
          "dependencies": [
            "Loop"
          ]
        }
      ]
    }
  ]
}
`
	if out != want {
		t.Errorf("got:\n%s\nwant:\n%s", out, want)
	}
}

func TestPathRefusesBlankTourName(t *testing.T) {
	dir := setupTestGraph(t)
	out, code, _ := executeCommandWithExit("path", "-d", dir, "--save-tour", " ")
	if code != 1 || !strings.Contains(out, "tour name cannot be empty") {
		t.Errorf("expected a blank tour name to be refused, got code %d:\n%s", code, out)
	}
}
