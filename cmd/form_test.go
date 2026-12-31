package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormListsLeftOutFiles(t *testing.T) {
	dir := setupTestGraph(t)
	write := func(name string) {
		t.Helper()
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		content := "x"
		if name == "items.yaml" {
			content = "items: []\n"
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	form := func() string {
		t.Helper()
		// The archive is inside the graph, so it must not list or pack itself.
		out, exitCode, _ := executeCommandWithExit("form", dir, "-o", filepath.Join(dir, "graph.zip"))
		if exitCode != 0 {
			t.Fatalf("form failed: %s", out)
		}
		return out
	}

	for _, name := range []string{"image.png", "items.yaml", ".env", ".materials/book.pdf", "public/index.html", "old.kng"} {
		write(name)
	}
	if out := form(); strings.Contains(out, "Left out") {
		t.Errorf("expected nothing to be listed, got: %s", out)
	}

	write("sub/paper.pdf")
	if out := form(); !strings.Contains(out, "Left out 1 file that isn't part of the graph:\n  sub/paper.pdf\n") {
		t.Errorf("expected paper.pdf to be listed, got: %s", out)
	}

	write("assets/a.png")
	write("vendor/deep/v.md")
	want := "Left out 3 files that aren't part of the graph:\n  assets/a.png\n  sub/paper.pdf\n  vendor/deep/v.md\n"
	if out := form(); !strings.Contains(out, want) {
		t.Errorf("expected %q in output, got: %s", want, out)
	}

	for i := range maxLeftOutShown {
		write(fmt.Sprintf("data/%02d.csv", i))
	}
	if out := form(); !strings.Contains(out, "Left out 23 files") || !strings.HasSuffix(out, "  ...and 3 more\n") {
		t.Errorf("expected a shortened list, got: %s", out)
	}
}
