package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Carter907/qst/internal/graph"
)

func TestFormatCommand(t *testing.T) {
	dir := setupTestGraph(t)

	// Add unformatted files (nested, empty, special characters) and ignored dirs
	for _, sub := range []string{"Objects", ".materials", "public"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatalf("mkdir %s failed: %v", sub, err)
		}
	}

	plainPath := filepath.Join(dir, "Objects", "Null & Undefined.md")
	emptyPath := filepath.Join(dir, "Objects", "Untitled.md")
	materialsPath := filepath.Join(dir, ".materials", "Study Sheet.md")
	publicPath := filepath.Join(dir, "public", "Generated.md")

	if err := os.WriteFile(plainPath, []byte("# Null & Undefined\n\nPlain body content.\n"), 0o644); err != nil {
		t.Fatalf("write plainPath failed: %v", err)
	}
	if err := os.WriteFile(emptyPath, []byte{}, 0o644); err != nil {
		t.Fatalf("write emptyPath failed: %v", err)
	}
	if err := os.WriteFile(materialsPath, []byte("# Study Sheet\n"), 0o644); err != nil {
		t.Fatalf("write materialsPath failed: %v", err)
	}
	if err := os.WriteFile(publicPath, []byte("# Generated\n"), 0o644); err != nil {
		t.Fatalf("write publicPath failed: %v", err)
	}

	// 1. --dry-run previews without modifying files
	out, exitCode, err := executeCommandWithExit("format", "-d", dir, "--dry-run")
	if err != nil || exitCode != 0 {
		t.Fatalf("dry-run failed: err=%v code=%d out=%s", err, exitCode, out)
	}
	if !strings.Contains(out, "would format") || !strings.Contains(out, "Summary (dry-run): 2 would format, 3 skipped, 0 error(s)") {
		t.Errorf("unexpected dry-run output:\n%s", out)
	}
	rawAfterDryRun, _ := os.ReadFile(plainPath)
	if graph.DetectFrontmatter(rawAfterDryRun) != graph.FrontmatterNone {
		t.Errorf("expected plainPath to remain unformatted after --dry-run")
	}

	// 2. Real format run formats only unformatted non-ignored files with lowest scope
	out, exitCode, err = executeCommandWithExit("format", "-d", dir, "--tags", "js,core")
	if err != nil || exitCode != 0 {
		t.Fatalf("format failed: err=%v code=%d out=%s", err, exitCode, out)
	}
	if !strings.Contains(out, "Summary: 2 formatted, 3 skipped, 0 error(s)") {
		t.Errorf("unexpected format summary:\n%s", out)
	}

	g, err := graph.ParseGuide(plainPath)
	if err != nil {
		t.Fatalf("ParseGuide failed on formatted plainPath: %v", err)
	}
	if g.Metadata.Scope != "definition" {
		t.Errorf("expected default lowest scope 'definition', got %q", g.Metadata.Scope)
	}
	if len(g.Metadata.Tags) != 2 || g.Metadata.Tags[0] != "js" || g.Metadata.Tags[1] != "core" {
		t.Errorf("expected tags [js core], got %v", g.Metadata.Tags)
	}
	if !strings.Contains(g.Body, "Plain body content.") {
		t.Errorf("expected body preserved, got %q", g.Body)
	}

	if _, err := graph.ParseGuide(emptyPath); err != nil {
		t.Fatalf("ParseGuide failed on formatted emptyPath: %v", err)
	}

	// Ignored directories must remain untouched
	matRaw, _ := os.ReadFile(materialsPath)
	if graph.DetectFrontmatter(matRaw) != graph.FrontmatterNone {
		t.Errorf("expected .materials file to remain untouched")
	}
	pubRaw, _ := os.ReadFile(publicPath)
	if graph.DetectFrontmatter(pubRaw) != graph.FrontmatterNone {
		t.Errorf("expected public/ file to remain untouched")
	}

	// 3. Idempotency: re-running format skips all files
	out, exitCode, err = executeCommandWithExit("format", "-d", dir)
	if err != nil || exitCode != 0 {
		t.Fatalf("second format failed: err=%v code=%d out=%s", err, exitCode, out)
	}
	if !strings.Contains(out, "Summary: 0 formatted, 5 skipped, 0 error(s)") {
		t.Errorf("expected all files skipped on second run, got:\n%s", out)
	}

	// 4. Resulting graph passes `qst validate` (excluding empty Untitled.md, which validate flags for empty body)
	if err := os.Remove(emptyPath); err != nil {
		t.Fatalf("failed to remove emptyPath before validate: %v", err)
	}
	out, exitCode, err = executeCommandWithExit("validate", dir)
	if err != nil || exitCode != 0 {
		t.Fatalf("validate failed after format: err=%v code=%d out=%s", err, exitCode, out)
	}
}

func TestFormatCommandTargetsAndErrors(t *testing.T) {
	dir := setupTestGraph(t)

	subA := filepath.Join(dir, "SubA")
	subB := filepath.Join(dir, "SubB")
	if err := os.MkdirAll(subA, 0o755); err != nil {
		t.Fatalf("mkdir SubA failed: %v", err)
	}
	if err := os.MkdirAll(subB, 0o755); err != nil {
		t.Fatalf("mkdir SubB failed: %v", err)
	}

	fileA := filepath.Join(subA, "GuideA.md")
	fileB := filepath.Join(subB, "GuideB.md")
	brokenFile := filepath.Join(subB, "Broken.md")
	txtFile := filepath.Join(subA, "readme.txt")

	_ = os.WriteFile(fileA, []byte("# Guide A\n"), 0o644)
	_ = os.WriteFile(fileB, []byte("# Guide B\n"), 0o644)
	_ = os.WriteFile(brokenFile, []byte("---\nscope: definition\n# unclosed\n"), 0o644)
	_ = os.WriteFile(txtFile, []byte("plain text\n"), 0o644)

	// 1. Invalid scope fails fast before touching files
	out, exitCode, _ := executeCommandWithExit("format", subA, "--scope", "nonexistent")
	if exitCode != 1 || !strings.Contains(out, "invalid scope") {
		t.Errorf("expected exit 1 and invalid scope error, got %d, out:\n%s", exitCode, out)
	}

	// 2. Non-.md file target fails fast
	out, exitCode, _ = executeCommandWithExit("format", txtFile)
	if exitCode != 1 || !strings.Contains(out, "not a .md file") {
		t.Errorf("expected exit 1 and not a .md file error, got %d, out:\n%s", exitCode, out)
	}

	// 3. Missing target path fails fast
	out, exitCode, _ = executeCommandWithExit("format", filepath.Join(dir, "DoesNotExist.md"))
	if exitCode != 1 || !strings.Contains(out, "does not exist") {
		t.Errorf("expected exit 1 and does not exist error, got %d, out:\n%s", exitCode, out)
	}

	// 4. Targeting SubA without -d auto-discovers manifest.yaml and leaves SubB untouched
	out, exitCode, err := executeCommandWithExit("format", subA, "--scope", "description")
	if err != nil || exitCode != 0 {
		t.Fatalf("format SubA failed: err=%v code=%d out=%s", err, exitCode, out)
	}
	gA, err := graph.ParseGuide(fileA)
	if err != nil {
		t.Fatalf("ParseGuide failed on GuideA: %v", err)
	}
	if gA.Metadata.Scope != "description" {
		t.Errorf("expected scope 'description', got %q", gA.Metadata.Scope)
	}
	rawB, _ := os.ReadFile(fileB)
	if graph.DetectFrontmatter(rawB) != graph.FrontmatterNone {
		t.Errorf("expected GuideB in SubB to remain untouched")
	}

	// 5. Malformed frontmatter logs error, still formats valid siblings, and exits 1
	out, exitCode, _ = executeCommandWithExit("format", subB)
	if exitCode != 1 {
		t.Errorf("expected exit code 1 when malformed file encountered, got %d, out:\n%s", exitCode, out)
	}
	if !strings.Contains(out, "unclosed frontmatter delimiter") || !strings.Contains(out, "Summary: 1 formatted, 0 skipped, 1 error(s)") {
		t.Errorf("unexpected output for malformed batch:\n%s", out)
	}
	if _, err := graph.ParseGuide(fileB); err != nil {
		t.Errorf("expected valid sibling GuideB to still be formatted: %v", err)
	}

	// 6. Relative positional target combined with -d resolves against --dir
	subC := filepath.Join(dir, "SubC")
	if err := os.MkdirAll(subC, 0o755); err != nil {
		t.Fatalf("mkdir SubC failed: %v", err)
	}
	fileC := filepath.Join(subC, "GuideC.md")
	if err := os.WriteFile(fileC, []byte("# Guide C\n"), 0o644); err != nil {
		t.Fatalf("write GuideC failed: %v", err)
	}
	out, exitCode, err = executeCommandWithExit("format", "-d", dir, "SubC", "--scope", "description")
	if err != nil || exitCode != 0 {
		t.Fatalf("format -d <dir> SubC failed: err=%v code=%d out=%s", err, exitCode, out)
	}
	gC, err := graph.ParseGuide(fileC)
	if err != nil {
		t.Fatalf("ParseGuide failed on GuideC: %v", err)
	}
	if gC.Metadata.Scope != "description" {
		t.Errorf("expected GuideC scope 'description', got %q", gC.Metadata.Scope)
	}
}

func TestFormatLeavesNotesInStudyFolders(t *testing.T) {
	dir := setupTestGraph(t)
	for _, name := range []string{"quizzes/README.md", "algebra/quizzes/Tests.md"} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("# Notes\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for _, args := range [][]string{{"-d", dir}, {filepath.Join(dir, "quizzes")}, {filepath.Join(dir, "algebra")}} {
		out, exitCode, _ := executeCommandWithExit(append([]string{"format", "--dry-run"}, args...)...)
		wantTests := !strings.HasSuffix(args[0], "quizzes")
		if exitCode != 0 || strings.Contains(out, "README.md") || strings.Contains(out, "Tests.md") != wantTests {
			t.Errorf("format %v: exit code %d, output:\n%s", args, exitCode, out)
		}
	}
}
