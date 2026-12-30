package graph

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestValidateSources(t *testing.T) {
	const (
		needsFormat = "sources need 'format: 3'"
		invalidURL  = "source 'Book' has an invalid url"
	)
	withURL := func(url string) string { return "format: 3\nsources: [{title: Book, url: \"" + url + "\"}]\n" }

	tests := []struct {
		name     string
		manifest string
		wantErr  string
	}{
		{"none", "", ""},
		{"empty list at format 1", "sources: []\n", ""},
		{"format 3 without sources", "format: 3\n", ""},
		{"every field", "format: 3\nsources: [{title: Book, by: Ada and Ben, url: \"https://example.com/book\", note: Sets the order.}]\n", ""},
		{"title only", "format: 3\nsources: [{title: Book}]\n", ""},
		{"with credits", "format: 3\nauthors: [Ada]\nlicense: CC-BY-4.0\nsources: [{title: Book}]\n", ""},
		{"without a format", "sources: [{title: Book}]\n", needsFormat},
		{"at format 2", "format: 2\nsources: [{title: Book}]\n", needsFormat},
		{"no title", "format: 3\nsources: [{title: Book}, {by: Ada}]\n", "source 2 has no title"},
		{"blank title", "format: 3\nsources: [{title: \" \"}]\n", "source 1 has no title"},
		{"repeated title", "format: 3\nsources: [{title: Book}, {title: \"Book \"}]\n", "'Book' more than once"},
		{"http", withURL("http://example.com"), ""},
		{"uppercase scheme", withURL("HTTPS://example.com"), ""},
		{"script", withURL("javascript:alert(1)"), invalidURL},
		{"local file", withURL("file:///home/ada/book.pdf"), invalidURL},
		{"path", withURL(".materials/book.pdf"), invalidURL},
		{"no scheme", withURL("example.com/book"), invalidURL},
		{"no host", withURL("https://"), invalidURL},
		{"blank url", withURL(" "), invalidURL},
		{"space before url", withURL(" https://example.com"), invalidURL},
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

func TestEditingGraphKeepsSources(t *testing.T) {
	const sources = "sources:\n    - title: Book # the 2nd edition\n      by: Ada and Ben\n      url: https://example.com/book\n      note: Sets the order.\n"
	want := []Source{{Title: "Book", By: "Ada and Ben", URL: "https://example.com/book", Note: "Sets the order."}}

	// Saving a manifest with an anchor rewrites every field instead of only the tours.
	for name, scopes := range map[string]string{
		"tours only":     "scopes: [definition]\n",
		"whole manifest": "base: &base [definition]\nscopes: *base\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeFormatGraph(t, "manifest.yaml", "format: 3\n"+sources+"title: Test\n"+scopes)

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
			if config.Format != 3 || !reflect.DeepEqual(config.Sources, want) {
				t.Errorf("expected format 3 and %+v, got format %d and %+v", want, config.Format, config.Sources)
			}
			saved, err := os.ReadFile(filepath.Join(dir, "manifest.yaml"))
			if err != nil {
				t.Fatalf("failed to read manifest: %v", err)
			}
			if name == "tours only" && !strings.Contains(string(saved), sources) {
				t.Errorf("expected the sources to keep their comment, got:\n%s", saved)
			}
		})
	}
}
