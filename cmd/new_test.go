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
