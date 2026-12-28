package graph

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateCredits(t *testing.T) {
	const needsFormat = "authors and license need 'format: 2'"

	tests := []struct {
		name     string
		manifest string
		wantErr  string
	}{
		{"neither", "", ""},
		{"empty fields at format 1", "authors: []\nlicense: \"\"\n", ""},
		{"both", "format: 2\nauthors: [Ada, Ben]\nlicense: CC-BY-4.0\n", ""},
		{"authors only", "format: 2\nauthors: [Ada]\n", ""},
		{"license only", "format: 2\nlicense: All rights reserved\n", ""},
		{"format 2 without either", "format: 2\n", ""},
		{"authors without a format", "authors: [Ada]\n", needsFormat},
		{"license at format 1", "format: 1\nlicense: CC-BY-4.0\n", needsFormat},
		{"blank author", "format: 2\nauthors: [Ada, \" \"]\n", "blank name"},
		{"repeated author", "format: 2\nauthors: [Ada, \"Ada \"]\n", "'Ada' more than once"},
		{"blank license", "format: 2\nlicense: \"  \"\n", "license is blank"},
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

func TestResolveLicense(t *testing.T) {
	tests := []struct{ license, wantName, wantURL string }{
		{"CC-BY-SA-4.0", "CC BY-SA 4.0", "https://creativecommons.org/licenses/by-sa/4.0/"},
		{" cc-by-4.0 ", "CC BY 4.0", "https://creativecommons.org/licenses/by/4.0/"},
		{"CC0-1.0", "CC0 1.0", "https://creativecommons.org/publicdomain/zero/1.0/"},
		{"All rights reserved", "All rights reserved", ""},
		{"CC-BY-3.0", "CC-BY-3.0", ""},
		{"", "", ""},
	}
	for _, tt := range tests {
		if got := ResolveLicense(tt.license); got.Name != tt.wantName || got.URL != tt.wantURL {
			t.Errorf("ResolveLicense(%q) = %+v, want {%s %s}", tt.license, got, tt.wantName, tt.wantURL)
		}
	}
}

func TestEditingGraphKeepsCredits(t *testing.T) {
	const credits = "authors: [Ada, Ben]\nlicense: CC-BY-4.0\n"
	dir := writeFormatGraph(t, "manifest.yaml", "format: 2\n"+credits+"title: Test\nscopes: [definition]\n")

	if err := CreateTour(dir, TourConfig{Name: "Tour", Guides: []string{"Guide"}}); err != nil {
		t.Fatalf("CreateTour: %v", err)
	}
	if _, err := RenameGuide(dir, "Guide", "Renamed"); err != nil {
		t.Fatalf("RenameGuide: %v", err)
	}
	if _, _, err := DeleteGuide(dir, "Renamed", false); err != nil {
		t.Fatalf("DeleteGuide: %v", err)
	}

	saved, err := os.ReadFile(filepath.Join(dir, "manifest.yaml"))
	if err != nil {
		t.Fatalf("failed to read manifest: %v", err)
	}
	if !strings.HasPrefix(string(saved), "format: 2\n") || !strings.Contains(string(saved), credits) {
		t.Errorf("expected the format and credits to be kept, got:\n%s", saved)
	}
}
