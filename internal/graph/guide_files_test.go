package graph

import (
	"archive/zip"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeGuideFiles writes a graph with every path in testdata/guide_files.json, and returns its guides' paths.
func writeGuideFiles(t *testing.T) (dir string, guidePaths []string) {
	t.Helper()
	data, err := os.ReadFile("testdata/guide_files.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Guides    []string `json:"guides"`
		NotGuides []string `json:"not_guides"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}

	dir = writeFormatGraph(t, "manifest.yaml", "title: Test\nscopes: [definition]\n")
	for _, name := range slices.Concat(cases.Guides, cases.NotGuides) {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("---\nscope: definition\n---\nText.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir, cases.Guides
}

func TestGuideFiles(t *testing.T) {
	dir, paths := writeGuideFiles(t)
	want := []string{"Guide"} // from writeFormatGraph
	for _, p := range paths {
		want = append(want, strings.TrimSuffix(filepath.Base(p), ".md"))
	}
	slices.Sort(want)

	guides, err := ParseGraph(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := slices.Sorted(maps.Keys(guides)); !slices.Equal(got, want) {
		t.Errorf("guides = %v, want %v", got, want)
	}

	// An archive holds the same guides, and lists the other files it leaves out.
	archive := filepath.Join(t.TempDir(), "test.kng")
	leftOut, err := ArchiveGraph(dir, archive)
	if err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	var got []string
	for _, f := range r.File {
		if f.Name != "manifest.yaml" {
			got = append(got, strings.TrimSuffix(filepath.Base(f.Name), ".md"))
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("archived = %v, want %v", got, want)
	}
	if !slices.Contains(leftOut, "quizzes/README.md") || slices.Contains(leftOut, "node_modules/Package.md") {
		t.Errorf("left out = %v", leftOut)
	}
}
