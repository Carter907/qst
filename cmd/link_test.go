package cmd

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Carter907/qst/internal/graph"
)

func TestLinkAndUnlinkPrerequisite(t *testing.T) {
	dir := setupTestGraph(t)

	// 1. Link prerequisite Def 2 -> Def 1
	out, err := executeCommand("link", "Def 1", "--dir", dir, "--prereq", "Def 2")
	if err != nil {
		t.Fatalf("link prerequisite error: %v, out: %s", err, out)
	}

	// Verify file content has prerequisite
	content, err := os.ReadFile(filepath.Join(dir, "Def 1.md"))
	if err != nil {
		t.Fatalf("failed to read Def 1: %v", err)
	}
	if !strings.Contains(string(content), "Def 2") {
		t.Fatalf("expected Def 2 in prerequisites, got:\n%s", string(content))
	}

	// 2. Unlink prerequisite
	out, err = executeCommand("unlink", "Def 1", "--dir", dir, "--prereq", "Def 2")
	if err != nil {
		t.Fatalf("unlink error: %v, out: %s", err, out)
	}

	content, _ = os.ReadFile(filepath.Join(dir, "Def 1.md"))
	if strings.Contains(string(content), "Def 2") {
		t.Fatalf("expected Def 2 removed from prerequisites, got:\n%s", string(content))
	}
}

func TestLinkAndUnlinkSubguide(t *testing.T) {
	dir := setupTestGraph(t)

	// 1. Link subguide Def 1 to Desc 1
	out, err := executeCommand("link", "Desc 1", "--dir", dir, "--subguide", "Def 1", "--segment", "3-3")
	if err != nil {
		t.Fatalf("link subguide error: %v, out: %s", err, out)
	}

	content, err := os.ReadFile(filepath.Join(dir, "Desc 1.md"))
	if err != nil {
		t.Fatalf("failed to read Desc 1: %v", err)
	}
	if !strings.Contains(string(content), "Def 1") || !strings.Contains(string(content), "3-3") {
		t.Fatalf("expected subguide Def 1 with segment 3-3, got:\n%s", string(content))
	}

	// 2. Update subguide in place with new segment
	out, err = executeCommand("link", "Desc 1", "--dir", dir, "--subguide", "Def 1", "--segment", "2-3")
	if err != nil {
		t.Fatalf("link update error: %v, out: %s", err, out)
	}

	guide, err := graph.ParseGuide(filepath.Join(dir, "Desc 1.md"))
	if err != nil {
		t.Fatalf("failed to parse Desc 1: %v", err)
	}
	if len(guide.Metadata.SubGuides) != 1 {
		t.Fatalf("expected exactly 1 subguide after in-place update, got: %d", len(guide.Metadata.SubGuides))
	}
	if guide.Metadata.SubGuides[0].Segment != "2-3" {
		t.Fatalf("expected updated segment 2-3, got: %v", guide.Metadata.SubGuides[0])
	}

	// 3. Unlink subguide
	out, err = executeCommand("unlink", "Desc 1", "--dir", dir, "--subguide", "Def 1")
	if err != nil {
		t.Fatalf("unlink subguide error: %v, out: %s", err, out)
	}

	guide, _ = graph.ParseGuide(filepath.Join(dir, "Desc 1.md"))
	if len(guide.Metadata.SubGuides) != 0 {
		t.Fatalf("expected Def 1 removed from subguides, got: %v", guide.Metadata.SubGuides)
	}
}

func TestBatchLinkAndPreview(t *testing.T) {
	dir := setupTestGraph(t)

	// 1. Preview body lines
	outPrev, err := executeCommand("link", "Desc 1", "-d", dir, "--preview")
	if err != nil {
		t.Fatalf("preview failed: %v", err)
	}
	if !strings.Contains(outPrev, "Body Lines Preview: Desc 1") || !strings.Contains(outPrev, "[L  3]") {
		t.Errorf("unexpected preview output:\n%s", outPrev)
	}

	// 2. Batch link subguides using comma-separated flag
	outLink, err := executeCommand("link", "Desc 1", "-d", dir, "--subguide", "Def 1, Def 2")
	if err != nil {
		t.Fatalf("batch link subguide failed: %v (out: %s)", err, outLink)
	}
	desc1, _ := graph.ParseGuide(filepath.Join(dir, "Desc 1.md"))
	if len(desc1.Metadata.SubGuides) != 2 {
		t.Fatalf("expected 2 subguides after batch link, got %d", len(desc1.Metadata.SubGuides))
	}
}

func TestLinkLenientWithInvalidGuides(t *testing.T) {
	dir := setupTestGraph(t)

	// Add unfinished/broken files and a duplicate guide ID
	if err := os.WriteFile(filepath.Join(dir, "WIP Draft.md"), []byte("# Unfinished draft\nNo frontmatter yet.\n"), 0644); err != nil {
		t.Fatalf("failed to write WIP Draft: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Broken YAML.md"), []byte("---\nscope: [broken\n---\n# Broken\n"), 0644); err != nil {
		t.Fatalf("failed to write Broken YAML: %v", err)
	}
	_ = os.MkdirAll(filepath.Join(dir, "subA"), 0755)
	_ = os.MkdirAll(filepath.Join(dir, "subB"), 0755)
	dupContent := "---\nscope: definition\nprerequisites: []\nsub_guides: []\ntags: []\n---\n# Dup\n"
	_ = os.WriteFile(filepath.Join(dir, "subA", "DupGuide.md"), []byte(dupContent), 0644)
	_ = os.WriteFile(filepath.Join(dir, "subB", "DupGuide.md"), []byte(dupContent), 0644)

	// 1. Linking two valid guides succeeds with a concise stderr warning
	res := executeCommandContext(context.TODO(), "link", "Def 1", "--dir", dir, "--prereq", "Def 2")
	if res.ExitCode != 0 || res.Err != nil {
		t.Fatalf("expected lenient link to succeed, got exit=%d err=%v combined=%s", res.ExitCode, res.Err, res.Combined)
	}
	if !strings.Contains(res.Stderr, "warning: skipped 3 invalid guide(s); run 'qst validate' for details") {
		t.Errorf("expected stderr warning about 3 skipped guides, got stderr=%q", res.Stderr)
	}
	if !strings.Contains(res.Stdout, "Successfully linked prerequisite 'Def 2' to 'Def 1'") {
		t.Errorf("expected success message on stdout, got stdout=%q", res.Stdout)
	}

	// 2. Targeting a broken guide fails with that specific file's parse error
	res = executeCommandContext(context.TODO(), "link", "WIP Draft", "--dir", dir, "--prereq", "Def 1")
	if res.ExitCode == 0 {
		t.Fatalf("expected link targeting broken guide to fail, got exit=0")
	}
	if !strings.Contains(res.Combined, "WIP Draft.md") || !strings.Contains(res.Combined, "missing YAML frontmatter") {
		t.Errorf("expected specific frontmatter parse error for WIP Draft.md, got:\n%s", res.Combined)
	}

	// 3. Referencing a broken guide via --prereq fails with that specific file's parse error
	res = executeCommandContext(context.TODO(), "link", "Def 1", "--dir", dir, "--prereq", "Broken YAML")
	if res.ExitCode == 0 {
		t.Fatalf("expected link with broken --prereq to fail, got exit=0")
	}
	if !strings.Contains(res.Combined, "Broken YAML.md") || !strings.Contains(res.Combined, "invalid frontmatter") {
		t.Errorf("expected specific YAML parse error for Broken YAML.md, got:\n%s", res.Combined)
	}

	// 4. Referencing a broken guide via --subguide fails with that specific file's parse error
	res = executeCommandContext(context.TODO(), "link", "Desc 1", "--dir", dir, "--subguide", "WIP Draft")
	if res.ExitCode == 0 {
		t.Fatalf("expected link with broken --subguide to fail, got exit=0")
	}
	if !strings.Contains(res.Combined, "WIP Draft.md") || !strings.Contains(res.Combined, "missing YAML frontmatter") {
		t.Errorf("expected specific frontmatter parse error for WIP Draft.md, got:\n%s", res.Combined)
	}

	// 5. Targeting a duplicated guide ID fails with the duplicate conflict error
	res = executeCommandContext(context.TODO(), "link", "DupGuide", "--dir", dir, "--prereq", "Def 1")
	if res.ExitCode == 0 {
		t.Fatalf("expected link targeting duplicate guide ID to fail, got exit=0")
	}
	if !strings.Contains(res.Combined, "duplicate guide ID 'DupGuide'") {
		t.Errorf("expected duplicate guide ID error, got:\n%s", res.Combined)
	}

	// 6. Other lenient commands (e.g. list and unlink) succeed with stderr warning
	res = executeCommandContext(context.TODO(), "list", "-d", dir)
	if res.ExitCode != 0 || res.Err != nil {
		t.Fatalf("expected lenient list to succeed, got exit=%d err=%v combined=%s", res.ExitCode, res.Err, res.Combined)
	}
	if !strings.Contains(res.Stdout, "Def 1") || !strings.Contains(res.Stderr, "warning: skipped 3 invalid guide(s)") {
		t.Errorf("unexpected list output: stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}

	res = executeCommandContext(context.TODO(), "unlink", "Def 1", "-d", dir, "--prereq", "Def 2")
	if res.ExitCode != 0 || res.Err != nil {
		t.Fatalf("expected lenient unlink to succeed, got exit=%d err=%v combined=%s", res.ExitCode, res.Err, res.Combined)
	}

	// 7. qst validate stays strict and reports all 3 errors in one pass
	res = executeCommandContext(context.TODO(), "validate", dir)
	if res.ExitCode == 0 {
		t.Fatalf("expected validate to fail on invalid guides, got exit=0")
	}
	for _, want := range []string{"3 error(s)", `"WIP Draft"`, "Broken YAML", "subA/DupGuide.md, subB/DupGuide.md"} {
		if !strings.Contains(res.Combined, want) {
			t.Errorf("expected validate output to contain %q, got:\n%s", want, res.Combined)
		}
	}
}

func TestNestedSubdirectoryGraphRootResolution(t *testing.T) {
	dir := setupTestGraph(t)

	// Create nested subdirectories inside the graph root
	sub1 := filepath.Join(dir, "ch1")
	sub2 := filepath.Join(dir, "ch2")
	if err := os.MkdirAll(sub1, 0o755); err != nil {
		t.Fatalf("failed to create ch1: %v", err)
	}
	if err := os.MkdirAll(sub2, 0o755); err != nil {
		t.Fatalf("failed to create ch2: %v", err)
	}

	g1 := "---\nscope: definition\nprerequisites: []\nsub_guides: []\ntags: []\n---\n\n## Nested 1\n"
	g2 := "---\nscope: definition\nprerequisites: []\nsub_guides: []\ntags: []\n---\n\n## Nested 2\n"
	if err := os.WriteFile(filepath.Join(sub1, "Nested 1.md"), []byte(g1), 0o644); err != nil {
		t.Fatalf("failed to write Nested 1: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sub2, "Nested 2.md"), []byte(g2), 0o644); err != nil {
		t.Fatalf("failed to write Nested 2: %v", err)
	}

	// 1. From outside the graph, passing a nested guide path walks up to graph root
	res := executeCommandContext(context.TODO(), "link", filepath.Join(sub1, "Nested 1.md"), "--prereq", filepath.Join(sub2, "Nested 2.md"))
	if res.ExitCode != 0 || res.Err != nil {
		t.Fatalf("link from outside with nested paths failed: code=%d err=%v out=%s", res.ExitCode, res.Err, res.Combined)
	}

	// 2. From the graph root, passing relative subdir paths resolves graph root to "."
	t.Run("from graph root", func(t *testing.T) {
		t.Chdir(dir)

		res := executeCommandContext(context.TODO(), "unlink", "ch1/Nested 1", "--prereq", "ch2/Nested 2")
		if res.ExitCode != 0 || res.Err != nil {
			t.Fatalf("unlink from graph root with subdir paths failed: code=%d err=%v out=%s", res.ExitCode, res.Err, res.Combined)
		}

		res = executeCommandContext(context.TODO(), "link", "ch1/Nested 1", "--prereq", "ch2/Nested 2")
		if res.ExitCode != 0 || res.Err != nil {
			t.Fatalf("link from graph root with subdir paths failed: code=%d err=%v out=%s", res.ExitCode, res.Err, res.Combined)
		}

		// qst add with a subdir path preserves the subdir while using graph root manifest
		res = executeCommandContext(context.TODO(), "add", "ch3/Nested 3", "--scope", "definition", "--prerequisites", "ch1/Nested 1")
		if res.ExitCode != 0 || res.Err != nil {
			t.Fatalf("add with subdir path failed: code=%d err=%v out=%s", res.ExitCode, res.Err, res.Combined)
		}
		if _, err := os.Stat(filepath.Join(dir, "ch3", "Nested 3.md")); err != nil {
			t.Fatalf("expected ch3/Nested 3.md to be created, got: %v", err)
		}
	})

	// 3. From inside a nested subdirectory, bare guide names walk up to graph root
	t.Run("from nested subdir", func(t *testing.T) {
		t.Chdir(sub1)

		res := executeCommandContext(context.TODO(), "inspect", "Nested 2")
		if res.ExitCode != 0 || res.Err != nil {
			t.Fatalf("inspect from nested subdir failed: code=%d err=%v out=%s", res.ExitCode, res.Err, res.Combined)
		}
		if !strings.Contains(res.Stdout, "Guide: Nested 2") {
			t.Errorf("expected inspect output for Nested 2, got:\n%s", res.Stdout)
		}
	})
}

func TestLinkAndAdd_ResilientSegments(t *testing.T) {
	dir := setupTestGraph(t)

	// Rewrite Desc 1 with a heading and an inline marker
	descPath := filepath.Join(dir, "Desc 1.md")
	descContent := `---
scope: description
prerequisites: []
sub_guides: []
tags: []
---
<!-- @def1 -->
Explains Def 1.
<!-- /@def1 -->
## Section Two
Details for section two.
`
	if err := os.WriteFile(descPath, []byte(descContent), 0o644); err != nil {
		t.Fatalf("failed to write Desc 1.md: %v", err)
	}

	// Link with marker selector succeeds
	res := executeCommandContext(context.Background(), "link", "Desc 1", "-d", dir, "--subguide", "Def 1", "--segment", "@def1")
	if res.ExitCode != 0 || res.Err != nil {
		t.Fatalf("link with @def1 failed: code=%d err=%v out=%s", res.ExitCode, res.Err, res.Combined)
	}

	// Link with heading selector succeeds (updates in place)
	res = executeCommandContext(context.Background(), "link", "Desc 1", "-d", dir, "--subguide", "Def 1", "--segment", "## Section Two")
	if res.ExitCode != 0 || res.Err != nil {
		t.Fatalf("link with heading selector failed: code=%d err=%v out=%s", res.ExitCode, res.Err, res.Combined)
	}

	// Link with non-existent marker fails
	res = executeCommandContext(context.Background(), "link", "Desc 1", "-d", dir, "--subguide", "Def 1", "--segment", "@nope")
	if res.ExitCode == 0 {
		t.Fatalf("expected non-zero exit for missing marker selector, got out=%s", res.Combined)
	}

	// qst add with initial body containing a marker validates and succeeds
	res = executeCommandContext(context.Background(), "add", "Desc Marker", "-d", dir,
		"--scope", "description",
		"--subguide", "Def 1",
		"--segment", "@m1",
		"--body", "<!-- @m1 -->\nBody text.\n<!-- /@m1 -->\n",
	)
	if res.ExitCode != 0 || res.Err != nil {
		t.Fatalf("add with resilient marker segment failed: code=%d err=%v out=%s", res.ExitCode, res.Err, res.Combined)
	}
}

func TestLinkAndUnlinkBothKinds(t *testing.T) {
	dir := setupTestGraph(t)
	path := filepath.Join(dir, "Desc 1.md")
	other := "---\nscope: description\n---\nOther.\n"
	if err := os.WriteFile(filepath.Join(dir, "Desc 2.md"), []byte(other), 0o644); err != nil {
		t.Fatal(err)
	}

	out, exitCode, _ := executeCommandWithExit("link", "Desc 1", "-d", dir, "--prereq", "Desc 2", "--subguide", "Def 1", "--segment", "## Desc 1")
	if exitCode != 0 || !strings.Contains(out, "linked prerequisite 'Desc 2'") || !strings.Contains(out, "linked subguide 'Def 1'") {
		t.Fatalf("link failed: exitCode=%d, out=%s", exitCode, out)
	}
	guide, err := graph.ParseGuide(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := guide.Metadata.Prerequisites; !slices.Equal(got, []string{"Desc 2"}) {
		t.Errorf("prerequisites = %v", got)
	}
	if got := guide.Metadata.SubGuides; !slices.Equal(got, []graph.SubGuideRelation{{Guide: "Def 1", Segment: "## Desc 1"}}) {
		t.Errorf("subguides = %v", got)
	}

	out, exitCode, _ = executeCommandWithExit("unlink", "Desc 1", "-d", dir, "--prereq", "Desc 2", "--subguide", "Def 1")
	if exitCode != 0 || !strings.Contains(out, "unlinked prerequisite 'Desc 2'") || !strings.Contains(out, "unlinked subguide 'Def 1'") {
		t.Fatalf("unlink failed: exitCode=%d, out=%s", exitCode, out)
	}
	guide, err = graph.ParseGuide(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(guide.Metadata.Prerequisites) != 0 || len(guide.Metadata.SubGuides) != 0 {
		t.Errorf("links remain: %+v", guide.Metadata)
	}
}

func TestLinkAndUnlinkSaveNothingOnError(t *testing.T) {
	dir := setupTestGraph(t)
	path := filepath.Join(dir, "Desc 1.md")
	files := map[string]string{
		"Desc 2.md": "---\nscope: description\n---\nOther.\n",
		"Desc 3.md": "---\nscope: description\nprerequisites: [Desc 1]\n---\nNeeds Desc 1.\n",
		"Desc 4.md": "---\nscope: description\n---\nLinked already.\n",
		"Desc 1.md": "---\nscope: description\nprerequisites: [Desc 4]\nsub_guides:\n  - guide: Def 1\n    segment: \"1\"\n---\nBody.\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"unknown second prerequisite", []string{"link", "--prereq", "Desc 2,Nope"}, "'Nope' does not exist"},
		{"second prerequisite makes a cycle", []string{"link", "--prereq", "Desc 2,Desc 3"}, "creates a cycle"},
		{"already linked", []string{"link", "--prereq", "Desc 2,Desc 4"}, "already linked"},
		{"bad subguide", []string{"link", "--prereq", "Desc 2", "--subguide", "Nope"}, "'Nope' does not exist"},
		{"bad segment", []string{"link", "--prereq", "Desc 2", "--subguide", "Def 2", "--segment", "## Nope"}, "invalid segment"},
		{"empty subguide", []string{"link", "--prereq", "Desc 2", "--subguide", ""}, "no subguide specified"},
		{"unlink missing subguide", []string{"unlink", "--prereq", "Desc 4", "--subguide", "Def 2"}, "'Def 2' not found"},
		{"unlink missing prerequisite", []string{"unlink", "--prereq", "Desc 2", "--subguide", "Def 1"}, "'Desc 2' not found"},
		{"unlink empty subguide", []string{"unlink", "--prereq", "Desc 4", "--subguide", ""}, "no subguide specified"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{tt.args[0], "Desc 1", "-d", dir}, tt.args[1:]...)
			out, exitCode, _ := executeCommandWithExit(args...)
			if exitCode != 1 || !strings.Contains(out, tt.wantErr) {
				t.Errorf("expected exitCode 1 and %q, got %d: %s", tt.wantErr, exitCode, out)
			}
			if strings.Contains(out, "Successfully") {
				t.Errorf("reported success: %s", out)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != files["Desc 1.md"] {
				t.Errorf("guide changed: %v\n%s", err, got)
			}
		})
	}
}

func TestLinkKeepsSavedSegment(t *testing.T) {
	dir := setupTestGraph(t)
	path := filepath.Join(dir, "Desc 1.md")
	link := func(args ...string) string {
		t.Helper()
		out, exitCode, _ := executeCommandWithExit(append([]string{"link", "Desc 1", "-d", dir}, args...)...)
		if exitCode != 0 {
			t.Fatalf("link %v failed: %s", args, out)
		}
		return out
	}
	wantSegments := func(want ...graph.SubGuideRelation) {
		t.Helper()
		guide, err := graph.ParseGuide(path)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(guide.Metadata.SubGuides, want) {
			t.Errorf("subguides = %v, want %v", guide.Metadata.SubGuides, want)
		}
	}
	saved := graph.SubGuideRelation{Guide: "Def 1", Segment: "## Desc 1"}
	link("--subguide", "Def 1", "--segment", saved.Segment)

	if out := link("--subguide", "Def 1"); !strings.Contains(out, "kept segment '## Desc 1'") {
		t.Errorf("expected the kept segment in output, got: %s", out)
	}
	wantSegments(saved)

	link("--subguide", "Def 1", "--segment", "")
	wantSegments(saved)

	// A new subguide in the same request doesn't take the saved segment.
	link("--subguide", "Def 1,Def 2")
	wantSegments(saved, graph.SubGuideRelation{Guide: "Def 2"})

	if out := link("--subguide", "Def 1", "--segment", "4"); strings.Contains(out, "kept") {
		t.Errorf("reported a kept segment after changing it: %s", out)
	}
	wantSegments(graph.SubGuideRelation{Guide: "Def 1", Segment: "4"}, graph.SubGuideRelation{Guide: "Def 2"})
}

func TestLinkPreviewShowsOnlyRealLines(t *testing.T) {
	dir := setupTestGraph(t)
	out, err := executeCommand("link", "Desc 1", "-d", dir, "--preview")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "[L  4] Line 3 has Def 1 reference.\n") || strings.Contains(out, "[L  5]") {
		t.Errorf("expected line 4 to be the last one, got:\n%s", out)
	}
}
