package graph

import (
	"archive/zip"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const walkTestGuide = "---\nscope: definition\n---\n# Guide\n"

// createLinkedGraph returns a symlink to a graph directory holding A.md and sub/B.md.
func createLinkedGraph(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	for name, content := range map[string]string{
		"manifest.yaml": "title: Linked\nscopes: [definition]\n",
		"A.md":          walkTestGuide,
		"sub/B.md":      walkTestGuide,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write failed: %v", err)
		}
	}

	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}
	return link
}

func TestWalkMarkdownFiles_SymlinkedRoot(t *testing.T) {
	link := createLinkedGraph(t)

	files, err := WalkMarkdownFiles(link)
	if err != nil {
		t.Fatalf("WalkMarkdownFiles() unexpected error: %v", err)
	}
	want := []string{filepath.Join(link, "A.md"), filepath.Join(link, "sub", "B.md")}
	if !slices.Equal(files, want) {
		t.Errorf("expected paths under the link %v, got %v", want, files)
	}
}

func TestWalkMarkdownFiles_DoesNotDescendIntoNestedDirSymlink(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink(createLinkedGraph(t), filepath.Join(dir, "nested")); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}

	files, err := WalkMarkdownFiles(dir)
	if err != nil {
		t.Fatalf("WalkMarkdownFiles() unexpected error: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("expected no files, got %v", files)
	}
}

func TestArchiveGraph_SymlinkedRoot(t *testing.T) {
	archivePath := filepath.Join(t.TempDir(), "linked.kng")
	if _, err := ArchiveGraph(createLinkedGraph(t), archivePath); err != nil {
		t.Fatalf("ArchiveGraph failed: %v", err)
	}

	r, err := zip.OpenReader(archivePath)
	if err != nil {
		t.Fatalf("failed to open archive: %v", err)
	}
	defer func() { _ = r.Close() }()
	var names []string
	for _, f := range r.File {
		names = append(names, f.Name)
	}
	slices.Sort(names)
	if want := []string{"A.md", "manifest.yaml", "sub/B.md"}; !slices.Equal(names, want) {
		t.Errorf("expected %v, got %v", want, names)
	}
}
