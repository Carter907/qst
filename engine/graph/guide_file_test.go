package graph

import (
	"maps"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Carter907/qst/engine/internal/graphlock"
)

func TestCreateGuideFile(t *testing.T) {
	dir := writeGraph(t, nil)
	meta := GuideMetadata{
		Prerequisites: []string{"A"}, SubGuides: []SubGuideDTO{{Guide: "B", Segment: "1-2"}}, Scope: "description", Tags: []string{"x"},
	}
	if err := CreateGuideFile(dir, filepath.Join(dir, "deep", "er", "Full.md"), meta, "# Full\n"); err != nil {
		t.Fatal(err)
	}
	if err := CreateGuideFile(dir, filepath.Join(dir, "Bare.md"), GuideMetadata{Scope: "definition"}, "Text\n\n"); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"manifest.yaml": editManifestText,
		"deep/er/Full.md": "---\nprerequisites:\n    - A\nsub_guides:\n    - guide: B\n      segment: 1-2\nscope: description\n" +
			"tags:\n    - x\n---\n\n# Full\n",
		"Bare.md": "---\nprerequisites: []\nsub_guides: []\nscope: definition\ntags: []\n---\n\nText\n\n",
	}
	if got := readGraph(t, dir); !maps.Equal(got, want) {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestCreateGuideFileRefusesTakenNames(t *testing.T) {
	dir := writeGraph(t, map[string]string{
		"sub/Guide.md":      guideText("definition", ""),
		"Broken.md":         "---\nscope: [\n---\n",
		"quizzes/Notes.md":  "not a guide\n",
		"assets/Ignored.md": "not a guide\n",
	})
	create := func(name string) func() error {
		return func() error {
			return CreateGuideFile(dir, filepath.Join(dir, filepath.FromSlash(name)), GuideMetadata{Scope: "definition"}, "")
		}
	}
	refuses(t, dir, "the file already exists", create("sub/Guide.md"))
	refuses(t, dir, "guide 'Guide' already exists in graph: ", create("Guide.md"))
	refuses(t, dir, "guide 'Guide' already exists in graph, and names can't differ only by case: ", create("new/gUIDE.md"))
	refuses(t, dir, "guide 'Broken' already exists in graph: ", create("new/Broken.md"))
	for _, name := range []string{"Notes.md", "Ignored.md"} {
		if err := create(name)(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCheckNewGuideNameSkipsTheFileItself(t *testing.T) {
	dir := writeGraph(t, map[string]string{"Guide.md": "# Plain\n"})
	if err := CheckNewGuideName(dir, "guide", filepath.Join(dir, "Guide.md")); err != nil {
		t.Error(err)
	}
}

func TestCreatingTheSameGuideTwiceAtOnce(t *testing.T) {
	dir := writeGraph(t, nil)
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Go(func() {
			path := filepath.Join(dir, string(rune('a'+i)), "Guide.md")
			errs[i] = CreateGuideFile(dir, path, GuideMetadata{Scope: "definition"}, "")
		})
	}
	wg.Wait()
	saved := 0
	for _, err := range errs {
		if err == nil {
			saved++
		}
	}
	if saved != 1 || len(readGraph(t, dir)) != 2 {
		t.Errorf("expected one guide, got %d saved: %v", saved, errs)
	}
}

func TestNewGuideCountsLines(t *testing.T) {
	for body, want := range map[string]int{"": 0, "\n": 0, "one": 1, "one\n": 1, "one\r\ntwo\r\n": 2, "one\n\n": 2} {
		if got := NewGuide("Guide", "definition", body); got.LineCount != want {
			t.Errorf("%q has %d lines, want %d", body, got.LineCount, want)
		}
	}
}

func TestCreateManifest(t *testing.T) {
	input := DefaultManifestInput("Title", "Text")
	input.StrictCoverage = true

	dir := t.TempDir()
	unlock, err := graphlock.Lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		name, created, err := CreateManifest(dir, input)
		if name != "manifest.yaml" || !created {
			t.Errorf("got %q, %v", name, created)
		}
		done <- err
	}()
	select {
	case err := <-done:
		unlock()
		t.Fatalf("CreateManifest didn't wait for the lock (error: %v)", err)
	case <-time.After(100 * time.Millisecond):
	}
	unlock()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	m, err := LoadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if m.Title != "Title" || m.Format != newGraphFormat || !m.StrictCoverage || !m.RequireSubguides || len(m.Scopes) != 4 {
		t.Errorf("unexpected manifest: %+v", m)
	}

	for _, name := range []string{"manifest.yaml", "quest.yaml"} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("format: 99\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		before := readGraph(t, dir)
		got, created, err := CreateManifest(dir, input)
		if err != nil || got != name || created {
			t.Errorf("%s: got %q, %v, %v", name, got, created, err)
		}
		if !maps.Equal(before, readGraph(t, dir)) {
			t.Errorf("%s was replaced", name)
		}
	}
}
