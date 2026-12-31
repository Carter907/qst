package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// addFiles writes files, named by their path with forward slashes, into a graph.
func addFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const (
	questionAbout = `items:
  - id: q1
    guide_id: GUIDE
    type: true_false
    prompt: Is it?
    choices:
      - {text: "True", correct: true}
      - {text: "False"}
`
	curriculum = `id: c
title: C
units:
  - id: u1
    title: U
    guides: [Def 1, Later, Soon]
`
	loneGuide = "---\nscope: definition\n---\n# Lone\n"
)

func TestCheckedGraphs(t *testing.T) {
	question := func(guide string) string { return strings.Replace(questionAbout, "GUIDE", guide, 1) }
	manifest := func(rest string) string {
		return "title: Test\nscopes: [definition, description]\n" + rest
	}
	tests := []struct {
		name     string
		files    map[string]string
		warnings string   // everything that validate prints after the "is valid" line
		errors   []string // parts of the errors, for a graph that is refused
	}{
		{name: "no study files"},
		{name: "question about a guide", files: map[string]string{"items.yaml": question("Def 1")}},
		{
			name:   "question about a missing guide",
			files:  map[string]string{"items.yaml": question("Dfe 1")},
			errors: []string{"Validation failed with 1 error(s):\nerror: ", `guide "Dfe 1" doesn't exist`},
		},
		{
			name:  "planned guides",
			files: map[string]string{"curriculums/c.yaml": curriculum},
			warnings: "warning: curriculums/c.yaml: unit \"u1\": guide \"Later\" doesn't exist, so it shows as planned\n" +
				"warning: curriculums/c.yaml: unit \"u1\": guide \"Soon\" doesn't exist, so it shows as planned\n",
		},
		{
			name:     "quiz question about a missing guide",
			files:    map[string]string{"quizzes/q.yaml": question("Gone")},
			warnings: "warning: quizzes/q.yaml: question \"q1\": guide \"Gone\" doesn't exist\n",
		},
		{
			name:     "one guide without links",
			files:    map[string]string{"Lone.md": loneGuide},
			warnings: "warning: 1 guide has no links; run 'qst stats' to see its name\n",
		},
		{
			name:  "guides without links and a planned guide",
			files: map[string]string{"Lone.md": loneGuide, "Alone.md": loneGuide, "curriculums/c.yaml": strings.Replace(curriculum, ", Soon", "", 1)},
			warnings: "warning: curriculums/c.yaml: unit \"u1\": guide \"Later\" doesn't exist, so it shows as planned\n" +
				"warning: 2 guides have no links; run 'qst stats' to see their names\n",
		},
		{
			name:   "unreadable quiz",
			files:  map[string]string{"quizzes/q.yaml": "items: [\n"},
			errors: []string{"quizzes/q.yaml"},
		},
		{
			name:   "missing title",
			files:  map[string]string{"manifest.yaml": "scopes: [definition, description]\n"},
			errors: []string{"error: Manifest title cannot be empty"},
		},
		{
			name:   "duplicate scope",
			files:  map[string]string{"manifest.yaml": "title: Test\nscopes: [definition, description, definition]\n"},
			errors: []string{`error: Duplicate scope "definition" in manifest`},
		},
		{
			name:   "tour without a name",
			files:  map[string]string{"manifest.yaml": manifest("tours:\n  - guides: [Def 1]\n")},
			errors: []string{"error: Tour #1 must have a non-empty name"},
		},
		{
			name:   "duplicate tour",
			files:  map[string]string{"manifest.yaml": manifest("tours:\n  - {name: A, guides: [Def 1]}\n  - {name: A, guides: [Def 2]}\n")},
			errors: []string{`error: Duplicate tour name "A"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := setupTestGraph(t)
			// The tour links every guide of the test graph.
			addFiles(t, dir, map[string]string{"manifest.yaml": manifest("tours:\n  - {name: All, guides: [Def 1, Def 2, Desc 1]}\n")})
			addFiles(t, dir, tt.files)
			archive := filepath.Join(t.TempDir(), "graph.kng")

			validate := executeCommandContext(t.Context(), "validate", dir)
			form := executeCommandContext(t.Context(), "form", dir, "-o", archive)
			_, statErr := os.Stat(archive)

			if tt.errors != nil {
				if validate.ExitCode != 1 || form.ExitCode != 1 {
					t.Errorf("exit codes: validate %d, form %d, want 1", validate.ExitCode, form.ExitCode)
				}
				for _, want := range tt.errors {
					if !strings.Contains(validate.Stderr, want) || !strings.Contains(form.Stderr, want) {
						t.Errorf("want %q in both:\nvalidate: %s\nform: %s", want, validate.Stderr, form.Stderr)
					}
				}
				if strings.Contains(validate.Combined, "is valid") {
					t.Errorf("validate calls the graph valid:\n%s", validate.Combined)
				}
				if !os.IsNotExist(statErr) {
					t.Error("form wrote an archive")
				}
				return
			}

			if validate.ExitCode != 0 || form.ExitCode != 0 || statErr != nil {
				t.Fatalf("validate: %s\nform: %s\narchive: %v", validate.Combined, form.Combined, statErr)
			}
			first, rest, _ := strings.Cut(validate.Stdout, "\n")
			if !strings.Contains(first, "is valid with") || rest != tt.warnings {
				t.Errorf("got:\n%s\nwant after the first line:\n%s", validate.Stdout, tt.warnings)
			}
		})
	}
}
