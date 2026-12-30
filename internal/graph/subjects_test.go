package graph

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestValidateSubjects(t *testing.T) {
	const needsFormat = "subjects need 'format: 4'"

	tests := []struct {
		name     string
		manifest string
		wantErr  string
	}{
		{"none", "", ""},
		{"empty list at format 1", "subjects: []\n", ""},
		{"format 4 without subjects", "format: 4\n", ""},
		{"one", "format: 4\nsubjects: [Mathematics]\n", ""},
		{"three", "format: 4\nsubjects: [Mathematics, Education, History]\n", ""},
		{"a name that isn't suggested", "format: 4\nsubjects: [Beekeeping]\n", ""},
		{"with sources", "format: 4\nsubjects: [Law]\nsources: [{title: Book}]\n", ""},
		{"without a format", "subjects: [Law]\n", needsFormat},
		{"at format 3", "format: 3\nsubjects: [Law]\n", needsFormat},
		{"blank", "format: 4\nsubjects: [Law, \" \"]\n", "blank name"},
		{"repeated", "format: 4\nsubjects: [Law, \"Law \"]\n", "'Law' more than once"},
		{"repeated in another case", "format: 4\nsubjects: [Law, law]\n", "'law' more than once"},
		{"four", "format: 4\nsubjects: [Arts, Law, Health, History]\n", "lists 4 names, but a graph can have up to 3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeFormatGraph(t, "manifest.yaml", tt.manifest+"title: Test\nscopes: [definition]\n")
			config, err := ParseConfig(dir)
			if err != nil {
				t.Fatalf("ParseConfig: %v", err)
			}
			guides, err := ParseGraph(dir)
			if err != nil {
				t.Fatalf("ParseGraph: %v", err)
			}
			err = ValidateGraph(guides, config)
			if tt.wantErr == "" && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("expected error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestEditingGraphKeepsSubjects(t *testing.T) {
	const subjects = "subjects: [Mathematics, Education] # main one first\n"
	want := []string{"Mathematics", "Education"}

	// Saving a manifest with an anchor rewrites every field instead of only the tours.
	for name, scopes := range map[string]string{
		"tours only":     "scopes: [definition]\n",
		"whole manifest": "base: &base [definition]\nscopes: *base\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeFormatGraph(t, "manifest.yaml", "format: 4\n"+subjects+"title: Test\n"+scopes)

			if err := CreateTour(dir, TourConfig{Name: "Tour", Guides: []string{"Guide"}}); err != nil {
				t.Fatalf("CreateTour: %v", err)
			}
			if _, err := RenameGuide(dir, "Guide", "Renamed"); err != nil {
				t.Fatalf("RenameGuide: %v", err)
			}
			if _, _, err := DeleteGuide(dir, "Renamed", false); err != nil {
				t.Fatalf("DeleteGuide: %v", err)
			}

			config, err := ParseConfig(dir)
			if err != nil {
				t.Fatalf("ParseConfig: %v", err)
			}
			if config.Format != 4 || !reflect.DeepEqual(config.Subjects, want) {
				t.Errorf("expected format 4 and %v, got format %d and %v", want, config.Format, config.Subjects)
			}
			saved, err := os.ReadFile(filepath.Join(dir, "manifest.yaml"))
			if err != nil {
				t.Fatalf("failed to read manifest: %v", err)
			}
			if name == "tours only" && !strings.Contains(string(saved), subjects) {
				t.Errorf("expected the subjects to keep their comment, got:\n%s", saved)
			}
		})
	}
}
