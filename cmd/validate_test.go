package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateStudyFiles(t *testing.T) {
	tests := []struct {
		name, file, content string
		exitCode            int
		want                string // everything after the "is valid" line, or part of the error
	}{
		{"no study files", "", "", 0, ""},
		{"known guide", "items.yaml", "items:\n  - guide_id: Def 1\n", 0, ""},
		{
			"one missing guide", "items.yaml", "items:\n  - guide_id: Dfe 1\n", 0,
			"Warning: 1 name in study files doesn't match any guide:\n  items.yaml:2: \"Dfe 1\"\n",
		},
		{
			"missing guides in a curriculum", "curriculums/c.yaml", "units:\n  - guides: [Def 1, Later, Soon]\n", 0,
			"Warning: 2 names in study files don't match any guide:\n  curriculums/c.yaml:2: \"Later\" (shows as planned)\n  curriculums/c.yaml:2: \"Soon\" (shows as planned)\n",
		},
		{"unreadable file", "quizzes/q.yaml", "items: [\n", 1, "failed to parse quizzes/q.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := setupTestGraph(t)
			if tt.file != "" {
				path := filepath.Join(dir, filepath.FromSlash(tt.file))
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			out, exitCode, _ := executeCommandWithExit("validate", dir)
			if exitCode != tt.exitCode {
				t.Errorf("exit code = %d, want %d", exitCode, tt.exitCode)
			}
			if exitCode != 0 {
				if !strings.Contains(out, tt.want) || strings.Contains(out, "is valid") {
					t.Errorf("unexpected output:\n%s", out)
				}
				return
			}
			first, rest, _ := strings.Cut(out, "\n")
			if !strings.Contains(first, "is valid with") || rest != tt.want {
				t.Errorf("got:\n%s\nwant after the first line:\n%s", out, tt.want)
			}
		})
	}
}
