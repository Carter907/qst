package graph

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFormatGraph(t *testing.T, filename, manifest string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		filename:   manifest,
		"Guide.md": "---\nscope: definition\n---\n# Guide\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("failed to write %s: %v", name, err)
		}
	}
	return dir
}

func TestManifestFormat(t *testing.T) {
	tooNew := fmt.Sprintf("format: %d\n", SupportedFormat+1)
	newer := fmt.Sprintf("uses format %d, but this version of qst supports up to format %d", SupportedFormat+1, SupportedFormat)
	const invalid = "invalid format in manifest"

	tests := []struct {
		name       string
		format     string
		wantFormat int
		wantErr    string
	}{
		{"missing", "", 0, ""},
		{"current", "format: 1\n", 1, ""},
		{"credits", "format: 2\n", 2, ""},
		{"sources", "format: 3\n", 3, ""},
		{"subjects", "format: 4\n", 4, ""},
		{"newer", tooNew, 0, newer},
		{"newer with a field that changed type", tooNew + "strict_coverage: {level: high}\n", 0, newer},
		{"zero", "format: 0\n", 0, invalid},
		{"negative", "format: -1\n", 0, invalid},
		{"text", "format: latest\n", 0, invalid},
		{"quoted number", "format: \"1\"\n", 0, invalid},
		{"decimal", "format: 1.5\n", 0, invalid},
		{"empty", "format:\n", 0, invalid},
		{"list", "format: [1]\n", 0, invalid},
	}

	for _, tt := range tests {
		for _, filename := range []string{"manifest.yaml", "quest.yaml"} {
			t.Run(tt.name+" in "+filename, func(t *testing.T) {
				dir := writeFormatGraph(t, filename, tt.format+"title: Test\nscopes: [definition]\n")

				config, configErr := ParseConfig(dir)
				_, graphErr := ParseGraphLenient(dir)

				for source, err := range map[string]error{"ParseConfig": configErr, "ParseGraphLenient": graphErr} {
					if tt.wantErr == "" && err != nil {
						t.Errorf("%s: unexpected error: %v", source, err)
					}
					if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
						t.Errorf("%s: expected error containing %q, got %v", source, tt.wantErr, err)
					}
				}
				if config.Format != tt.wantFormat {
					t.Errorf("expected format %d, got %d", tt.wantFormat, config.Format)
				}
			})
		}
	}
}

func TestParseGraphWithoutManifest(t *testing.T) {
	dir := writeFormatGraph(t, "manifest.yaml", "")
	if err := os.Remove(filepath.Join(dir, "manifest.yaml")); err != nil {
		t.Fatalf("failed to remove manifest: %v", err)
	}
	if _, err := ParseGraphLenient(dir); err != nil {
		t.Errorf("expected a graph without a manifest to parse, got: %v", err)
	}
}

func TestSavingManifestKeepsFormat(t *testing.T) {
	for name, format := range map[string]string{"present": "format: 1\n", "missing": ""} {
		t.Run(name, func(t *testing.T) {
			dir := writeFormatGraph(t, "manifest.yaml", format+"title: Test\nscopes: [definition]\n")
			if err := CreateTour(dir, TourConfig{Name: "Tour"}); err != nil {
				t.Fatalf("CreateTour: %v", err)
			}
			saved, err := os.ReadFile(filepath.Join(dir, "manifest.yaml"))
			if err != nil {
				t.Fatalf("failed to read manifest: %v", err)
			}
			if got := strings.Contains(string(saved), "format:"); got != (format != "") {
				t.Errorf("format present after save = %v, manifest:\n%s", got, saved)
			}
			if !strings.HasPrefix(string(saved), format+"title:") {
				t.Errorf("expected format to be kept at the top, got:\n%s", saved)
			}
		})
	}
}
