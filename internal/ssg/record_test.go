package ssg

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fileExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// buildForRecord builds src into out and returns any warnings.
func buildForRecord(t *testing.T, src, out string) (string, error) {
	t.Helper()
	var warnings strings.Builder
	err := BuildSiteWithOptions(BuildOptions{
		DirPath:    src,
		OutDir:     out,
		SkipVendor: true,
		WarnFunc:   func(format string, args ...any) { fmt.Fprintf(&warnings, format, args...) },
	})
	return warnings.String(), err
}

func mustBuildForRecord(t *testing.T, src, out string) string {
	t.Helper()
	warnings, err := buildForRecord(t, src, out)
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	return warnings
}

const recordTestGuide = "---\nscope: definition\n---\nBody.\n"

func recordTestGraph(t *testing.T, guides ...string) string {
	t.Helper()
	src := t.TempDir()
	writeTestFile(t, filepath.Join(src, "manifest.yaml"), "title: Test\nscopes: [definition]\ntours: []\n")
	for _, g := range guides {
		writeTestFile(t, filepath.Join(src, g+".md"), recordTestGuide)
	}
	return src
}

func TestBuildSite_RemovesStaleFiles(t *testing.T) {
	src := recordTestGraph(t, "Keep", "Old Name", "topic/Deleted", "mixed/Deleted Too")
	writeTestFile(t, filepath.Join(src, "images", "old.png"), "png")
	out := t.TempDir()
	mustBuildForRecord(t, src, out)

	// Files that qst did not create, including one beside a page that will be removed.
	own := []string{"CNAME", "404.html", ".git/config", "mixed/notes.html", "images2/mine.png"}
	for _, f := range own {
		writeTestFile(t, filepath.Join(out, f), "mine")
	}

	if err := os.Rename(filepath.Join(src, "Old Name.md"), filepath.Join(src, "New Name.md")); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"topic", "mixed", "images"} {
		if err := os.RemoveAll(filepath.Join(src, f)); err != nil {
			t.Fatal(err)
		}
	}
	if warnings := mustBuildForRecord(t, src, out); warnings != "" {
		t.Errorf("unexpected warnings: %s", warnings)
	}

	for _, f := range append([]string{"index.html", "Keep.html", "New Name.html", "assets/style.css"}, own...) {
		if !fileExists(filepath.Join(out, f)) {
			t.Errorf("expected %s to be kept", f)
		}
	}
	for _, f := range []string{"Old Name.html", "topic", "mixed/Deleted Too.html", "images"} {
		if fileExists(filepath.Join(out, f)) {
			t.Errorf("expected %s to be removed", f)
		}
	}
}

func TestBuildSite_WarnsAboutUnrecordedPages(t *testing.T) {
	for _, tt := range []struct{ name, record string }{
		{"no record", ""},
		{"damaged record", "{"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src, out := recordTestGraph(t, "Keep"), t.TempDir()
			writeTestFile(t, filepath.Join(out, "Old.html"), "old")
			writeTestFile(t, filepath.Join(out, "Keep.html"), "old")
			if tt.record != "" {
				writeTestFile(t, filepath.Join(out, buildRecordName), tt.record)
			}

			warnings := mustBuildForRecord(t, src, out)
			if !strings.Contains(warnings, "Old.html") || strings.Contains(warnings, "Keep.html") {
				t.Errorf("expected a warning about Old.html only, got: %s", warnings)
			}
			if !fileExists(filepath.Join(out, "Old.html")) {
				t.Error("removed a page that no build recorded")
			}
			if warnings := mustBuildForRecord(t, src, out); warnings != "" {
				t.Errorf("expected no warning on the second build, got: %s", warnings)
			}
		})
	}
}

func TestBuildSite_RemovalStaysInOutputFolder(t *testing.T) {
	src, parent := recordTestGraph(t, "Keep"), t.TempDir()
	out := filepath.Join(parent, "out")
	outside := filepath.Join(parent, "outside", "page.html")
	writeTestFile(t, outside, "mine")
	writeTestFile(t, filepath.Join(out, "CNAME"), "mine")
	record := fmt.Sprintf(`{"files": ["../outside/page.html", %q, "CNAME"]}`, filepath.ToSlash(outside))
	writeTestFile(t, filepath.Join(out, buildRecordName), record)

	mustBuildForRecord(t, src, out)
	if !fileExists(outside) || !fileExists(filepath.Join(out, "CNAME")) {
		t.Error("an edited record removed a file that no build created")
	}

	// A folder replaced by a symlink must not lead removal outside either.
	if err := os.Symlink(filepath.Dir(outside), filepath.Join(out, "topic")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	writeTestFile(t, filepath.Join(out, buildRecordName), `{"files": ["topic/page.html"]}`)
	if _, err := buildForRecord(t, src, out); err == nil || !strings.Contains(err.Error(), "topic/page.html") {
		t.Errorf("expected an error naming topic/page.html, got: %v", err)
	}
	if !fileExists(outside) {
		t.Error("removal followed a symlink out of the output folder")
	}
}

func TestBuildSite_FailedBuildKeepsTrackOfFiles(t *testing.T) {
	src, out := recordTestGraph(t, "Keep"), t.TempDir()
	mustBuildForRecord(t, src, out)

	// A folder where a page belongs makes the build fail after it has started writing.
	writeTestFile(t, filepath.Join(src, "Added.md"), recordTestGuide)
	writeTestFile(t, filepath.Join(src, "Blocked.md"), recordTestGuide)
	writeTestFile(t, filepath.Join(out, "Blocked.html", "file"), "mine")
	if _, err := buildForRecord(t, src, out); err == nil {
		t.Fatal("expected the build to fail")
	}
	if !fileExists(filepath.Join(out, "Added.html")) {
		t.Fatal("expected Added.html to be written before the failure")
	}

	for _, f := range []string{filepath.Join(src, "Added.md"), filepath.Join(src, "Blocked.md"), filepath.Join(out, "Blocked.html")} {
		if err := os.RemoveAll(f); err != nil {
			t.Fatal(err)
		}
	}
	mustBuildForRecord(t, src, out)
	if fileExists(filepath.Join(out, "Added.html")) {
		t.Error("lost track of a page written by a failed build")
	}
}
