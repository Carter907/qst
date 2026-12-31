package archive

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Carter907/qst/engine/graph"
)

const (
	testManifest = "title: Test\nscopes: [definition]\ntours: []\n"
	testGuide    = "---\nscope: definition\n---\n# Guide\n"
)

// writeFiles writes files to a new folder, given their slash-separated paths and content.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// pack packs a graph and returns the archive's path, the sorted names in it, and the files left out.
func pack(t *testing.T, dir string) (archivePath string, names, leftOut []string) {
	t.Helper()
	archivePath = filepath.Join(t.TempDir(), "new", "graph.kng")
	leftOut, err := Pack(dir, archivePath)
	if err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	for _, f := range r.File {
		names = append(names, f.Name)
	}
	slices.Sort(names)
	return archivePath, names, leftOut
}

// writeZip writes a zip archive with these entries, in order.
func writeZip(t *testing.T, headers ...zip.FileHeader) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.kng")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	w := zip.NewWriter(f)
	for _, header := range headers {
		entry, err := w.CreateHeader(&header)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(header.Name, "/") {
			continue
		}
		if _, err := entry.Write([]byte("..")); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPackAndUnpack(t *testing.T) {
	included := map[string]string{
		"manifest.yaml":           testManifest,
		"Guide.md":                testGuide,
		"sub/Nested.md":           testGuide,
		"diagram.mmd":             "graph TD\n    a --> b\n",
		"sub/Photo.PNG":           "\x89PNG\r\n\x00",
		"items.yaml":              "items: []\n",
		"quizzes/one.yaml":        "one",
		"quizzes/unit/two.yml":    "two",
		"curriculums/course.yaml": "course",
	}
	leftOut := []string{
		"assets/a.png", "config.yaml", "large.pdf", "quizzes/notes.txt", "sub/items.yaml", "sub/quizzes/one.yaml",
	}
	unlisted := []string{
		".hidden", ".materials/sheet.pdf", ".practice_history.json", "existing.kng", "node_modules/a.png",
		"public/index.html", "quizzes/.draft.yaml",
	}
	files := map[string]string{}
	for name, content := range included {
		files[name] = content
	}
	for _, name := range slices.Concat(leftOut, unlisted) {
		files[name] = "left out"
	}

	archivePath, names, gotLeftOut := pack(t, writeFiles(t, files))
	if !slices.Equal(gotLeftOut, leftOut) {
		t.Errorf("left out = %v, want %v", gotLeftOut, leftOut)
	}
	if len(names) != len(included) {
		t.Errorf("packed %v, want %d files", names, len(included))
	}

	dest := filepath.Join(t.TempDir(), "unpacked")
	if err := Unpack(archivePath, dest); err != nil {
		t.Fatal(err)
	}
	for name, want := range included {
		if got, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(name))); err != nil || string(got) != want {
			t.Errorf("%s = %q, %v, want %q", name, got, err, want)
		}
	}
	if loaded, err := graph.LoadFull(dest); err != nil || loaded.Graph.Title != "Test" || len(loaded.Guides) != 2 {
		t.Errorf("the unpacked graph didn't load as expected: %+v, %v", loaded, err)
	}
}

func TestPackHoldsEveryGuide(t *testing.T) {
	data, err := os.ReadFile("../graph/testdata/guide_files.json")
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
	files := map[string]string{"manifest.yaml": testManifest}
	for _, name := range slices.Concat(cases.Guides, cases.NotGuides) {
		files[name] = testGuide
	}

	_, names, leftOut := pack(t, writeFiles(t, files))
	want := append(slices.Clone(cases.Guides), "manifest.yaml")
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Errorf("packed %v, want %v", names, want)
	}
	if !slices.Contains(leftOut, "quizzes/README.md") || slices.Contains(leftOut, "node_modules/Package.md") {
		t.Errorf("left out = %v", leftOut)
	}
}

func TestPackInsideGraph(t *testing.T) {
	dir := writeFiles(t, map[string]string{"manifest.yaml": testManifest, "Guide.md": testGuide})
	leftOut, err := Pack(dir, filepath.Join(dir, "graph.zip"))
	if err != nil || len(leftOut) != 0 {
		t.Errorf("left out = %v, %v, want nothing", leftOut, err)
	}
}

func TestPackLinkedFolder(t *testing.T) {
	dir := writeFiles(t, map[string]string{"manifest.yaml": testManifest, "sub/Guide.md": testGuide})
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Skipf("can't make a symbolic link: %v", err)
	}
	_, names, _ := pack(t, link)
	if want := []string{"manifest.yaml", "sub/Guide.md"}; !slices.Equal(names, want) {
		t.Errorf("packed %v, want %v", names, want)
	}
}

func TestUnpackIntoCurrentFolder(t *testing.T) {
	archivePath, _, _ := pack(t, writeFiles(t, map[string]string{"manifest.yaml": testManifest, "sub/Guide.md": testGuide}))
	dir := t.TempDir()
	t.Chdir(dir)
	if err := Unpack(archivePath, "."); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sub", "Guide.md")); err != nil {
		t.Error(err)
	}
}

func TestUnpackStaysInFolder(t *testing.T) {
	for _, name := range []string{"../outside.txt", "sub/../../outside.txt", "../dest-2/outside.txt", "../outside/", ".."} {
		for _, relative := range []bool{false, true} {
			parent := t.TempDir()
			dest := filepath.Join(parent, "dest")
			if err := os.Mkdir(dest, 0o755); err != nil {
				t.Fatal(err)
			}
			archivePath := writeZip(t, zip.FileHeader{Name: name})
			if relative {
				t.Chdir(dest)
				dest = "."
			}
			if err := Unpack(archivePath, dest); err == nil || !strings.Contains(err.Error(), "illegal file path") {
				t.Errorf("%s into %s: expected an illegal file path, got %v", name, dest, err)
			}
			if entries, err := os.ReadDir(parent); err != nil || len(entries) != 1 {
				t.Errorf("%s into %s: wrote outside the folder: %v, %v", name, dest, entries, err)
			}
		}
	}
}

func TestUnpackDoesNotMakeLinks(t *testing.T) {
	link := zip.FileHeader{Name: "link"}
	link.SetMode(os.ModeSymlink | 0o777)
	parent := t.TempDir()
	// The link's target is "..", so following it would write to parent.
	if err := Unpack(writeZip(t, link, zip.FileHeader{Name: "link/outside.txt"}), filepath.Join(parent, "dest")); err == nil {
		t.Error("expected an error")
	}
	if _, err := os.Stat(filepath.Join(parent, "outside.txt")); !os.IsNotExist(err) {
		t.Errorf("wrote outside the folder: %v", err)
	}
	if info, err := os.Lstat(filepath.Join(parent, "dest", "link")); err != nil || !info.Mode().IsRegular() {
		t.Errorf("expected a normal file, got %v, %v", info, err)
	}
}
