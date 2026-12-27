package graph

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Graphs written before adherence was removed still carry it. The field must neither
// block validation nor survive the next save.
func TestRemovedAdherenceFieldsAreIgnored(t *testing.T) {
	tests := []struct {
		name       string
		adherences string
		adherence  string
	}{
		{"listed value", "adherences: [strict, detailed]\n", "    adherence: strict\n"},
		{"unlisted value", "adherences: [strict]\n", "    adherence: made_up\n"},
		{"value without a manifest list", "", "    adherence: strict\n"},
		{"manifest list without a value", "adherences: [strict]\n", ""},
		{"neither", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			parentPath := filepath.Join(dir, "Parent.md")
			files := map[string]string{
				"manifest.yaml": "title: Old Graph\nscopes: [definition, description]\n" + tt.adherences + "require_subguides: true\ntours: []\n",
				"Child.md":      "---\nscope: definition\n---\n# Child\n",
				"Parent.md":     "---\nscope: description\nsub_guides:\n  - guide: Child\n" + tt.adherence + "    segment: \"## Child\"\n---\n## Child\n\nText.\n",
			}
			for name, content := range files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
					t.Fatalf("failed to write %s: %v", name, err)
				}
			}

			manifest, err := ParseConfig(dir)
			if err != nil {
				t.Fatalf("ParseConfig: %v", err)
			}
			guides, err := ParseGraph(dir)
			if err != nil {
				t.Fatalf("ParseGraph: %v", err)
			}
			if err := ValidateGraph(guides, manifest); err != nil {
				t.Fatalf("ValidateGraph: %v", err)
			}

			if err := LinkGuides(parentPath, nil, []SubGuideRelation{{Guide: "Child", Segment: "1-3"}}); err != nil {
				t.Fatalf("UpsertSubGuide: %v", err)
			}
			if err := CreateTour(dir, TourConfig{Name: "Tour"}); err != nil {
				t.Fatalf("CreateTour: %v", err)
			}
			for _, path := range []string{parentPath, filepath.Join(dir, "manifest.yaml")} {
				saved, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("failed to read %s: %v", path, err)
				}
				if strings.Contains(string(saved), "adherence") {
					t.Errorf("expected saving to drop adherence, got:\n%s", saved)
				}
			}
		})
	}
}
