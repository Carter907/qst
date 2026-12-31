package graph

import (
	"os"
	"path/filepath"
	"testing"
)

// TestExamplesAreValid checks that every graph in examples/ is valid and has guides.
func TestExamplesAreValid(t *testing.T) {
	examplesDir := filepath.Join("..", "..", "examples")
	entries, err := os.ReadDir(examplesDir)
	if err != nil {
		t.Fatal(err)
	}

	found := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		found++
		t.Run(entry.Name(), func(t *testing.T) {
			dir := filepath.Join(examplesDir, entry.Name())
			ws, err := LoadFullStrict(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(ws.Guides) == 0 {
				t.Error("the graph has no guides")
			}
			res, err := Validate(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, issue := range res.Issues {
				if issue.Severity == "error" {
					t.Error(issue.Message)
				}
			}
		})
	}
	if found == 0 {
		t.Fatalf("no graphs found in %s", examplesDir)
	}
}
