package cmd

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Carter907/qst/internal/graph"
)

func TestAddCommand(t *testing.T) {
	dir := setupTestGraph(t)

	// 1. Missing scope in non-interactive mode should fail
	out, exitCode, _ := executeCommandWithExit("add", "MissingScope", "-d", dir)
	if exitCode != 1 || !strings.Contains(out, "--scope is required") {
		t.Errorf("expected exit code 1 and required scope error, got %d, out: %s", exitCode, out)
	}

	// 2. Invalid scope should fail
	out, exitCode, _ = executeCommandWithExit("add", "BadScope", "-d", dir, "--scope", "invalid_scope")
	if exitCode != 1 || !strings.Contains(out, "invalid scope") {
		t.Errorf("expected exit code 1 for invalid scope, got %d, out: %s", exitCode, out)
	}

	// 3. Unknown prerequisite should fail
	out, exitCode, _ = executeCommandWithExit("add", "BadPrereq", "-d", dir, "--scope", "definition", "--prerequisites", "NonExistent")
	if exitCode != 1 || !strings.Contains(out, "does not exist in graph") {
		t.Errorf("expected exit code 1 for unknown prereq, got %d, out: %s", exitCode, out)
	}

	// 4. Mismatched prerequisite scope should fail
	out, exitCode, _ = executeCommandWithExit("add", "MismatchedPrereq", "-d", dir, "--scope", "definition", "--prerequisites", "Desc 1")
	if exitCode != 1 || !strings.Contains(out, "does not match guide scope") {
		t.Errorf("expected exit code 1 for scope mismatch, got %d, out: %s", exitCode, out)
	}

	// 5. Valid addition with prerequisite, tags, and custom body
	out, exitCode, err := executeCommandWithExit("add", "Def 3", "-d", dir, "--scope", "definition", "--prerequisites", "Def 1", "--tags", "test,added", "--body", "## Def 3\n\nCustom content here.")
	if err != nil || exitCode != 0 {
		t.Fatalf("failed to add guide: %v (code %d, out: %s)", err, exitCode, out)
	}

	guide, err := graph.ParseGuide(filepath.Join(dir, "Def 3.md"))
	if err != nil {
		t.Fatalf("failed to parse added guide: %v", err)
	}
	if guide.Metadata.Scope != "definition" {
		t.Errorf("expected scope definition, got %s", guide.Metadata.Scope)
	}
	if len(guide.Metadata.Prerequisites) != 1 || guide.Metadata.Prerequisites[0] != "Def 1" {
		t.Errorf("expected prerequisite Def 1, got %v", guide.Metadata.Prerequisites)
	}
	if len(guide.Metadata.Tags) != 2 || guide.Metadata.Tags[0] != "test" {
		t.Errorf("expected tags [test, added], got %v", guide.Metadata.Tags)
	}
	if !strings.Contains(guide.Body, "Custom content here.") {
		t.Errorf("expected custom body, got:\n%s", guide.Body)
	}

	// 6. Valid addition of higher-tier guide with subguides
	out, exitCode, err = executeCommandWithExit("add", "Desc 2", "-d", dir, "--scope", "description", "--subguide", "Def 1, Def 2")
	if err != nil || exitCode != 0 {
		t.Fatalf("failed to add guide with subguides: %v (code %d, out: %s)", err, exitCode, out)
	}
	desc2, err := graph.ParseGuide(filepath.Join(dir, "Desc 2.md"))
	if err != nil {
		t.Fatalf("failed to parse Desc 2: %v", err)
	}
	if len(desc2.Metadata.SubGuides) != 2 {
		t.Fatalf("expected 2 subguides in Desc 2, got %d", len(desc2.Metadata.SubGuides))
	}

	// 7. --in-place without --file should fail
	out, exitCode, _ = executeCommandWithExit("add", "InPlaceFail", "-d", dir, "--scope", "definition", "--in-place")
	if exitCode != 1 || !strings.Contains(out, "--in-place requires --file") {
		t.Errorf("expected exit code 1 and '--in-place requires --file', got %d, out: %s", exitCode, out)
	}

	// 8. Valid --in-place addition transforming a raw markdown file
	draftPath := filepath.Join(dir, "RawDraft.md")
	rawBody := "## Raw Draft\n\nThis is existing body text from draft.\n"
	if err := os.WriteFile(draftPath, []byte(rawBody), 0644); err != nil {
		t.Fatalf("failed to write raw draft: %v", err)
	}

	out, exitCode, err = executeCommandWithExit("add", "RawDraft", "-d", dir, "--file", draftPath, "--in-place", "--scope", "definition", "--tags", "draft,imported")
	if err != nil || exitCode != 0 {
		t.Fatalf("failed to add guide in place: %v (code %d, out: %s)", err, exitCode, out)
	}
	if !strings.Contains(out, "Successfully added new guide: "+draftPath) {
		t.Errorf("unexpected output for in-place add: %s", out)
	}

	transformedGuide, err := graph.ParseGuide(draftPath)
	if err != nil {
		t.Fatalf("failed to parse transformed guide: %v", err)
	}
	if transformedGuide.Metadata.Scope != "definition" {
		t.Errorf("expected scope definition, got %s", transformedGuide.Metadata.Scope)
	}
	if len(transformedGuide.Metadata.Tags) != 2 || transformedGuide.Metadata.Tags[0] != "draft" || transformedGuide.Metadata.Tags[1] != "imported" {
		t.Errorf("expected tags [draft, imported], got %v", transformedGuide.Metadata.Tags)
	}
	if !strings.Contains(transformedGuide.Body, "This is existing body text from draft.") {
		t.Errorf("expected original draft content preserved in body, got:\n%s", transformedGuide.Body)
	}

	// 9. Missing guide name without --in-place should fail
	out, exitCode, _ = executeCommandWithExit("add", "-d", dir, "--scope", "definition")
	if exitCode != 1 || !strings.Contains(out, "guide name is required unless --in-place is used") {
		t.Errorf("expected exit code 1 and missing guide name error, got %d, out: %s", exitCode, out)
	}

	// 10. --in-place without [name] should derive name from --file and discover graph root
	draftNoNamePath := filepath.Join(dir, "InPlaceNoName.md")
	if err := os.WriteFile(draftNoNamePath, []byte("## In-Place No Name\n\nBody text.\n"), 0644); err != nil {
		t.Fatalf("failed to write draft file: %v", err)
	}
	out, exitCode, err = executeCommandWithExit("add", "--file", draftNoNamePath, "--in-place", "--scope", "definition")
	if err != nil || exitCode != 0 {
		t.Fatalf("failed to add guide in place without name: %v (code %d, out: %s)", err, exitCode, out)
	}
	noNameGuide, err := graph.ParseGuide(draftNoNamePath)
	if err != nil {
		t.Fatalf("failed to parse in-place guide without name: %v", err)
	}
	if noNameGuide.Metadata.Scope != "definition" {
		t.Errorf("expected scope definition, got %s", noNameGuide.Metadata.Scope)
	}

	// 11. --in-place with a mismatched [name] should fail
	mismatchPath := filepath.Join(dir, "MismatchDraft.md")
	if err := os.WriteFile(mismatchPath, []byte("## Mismatch\n"), 0644); err != nil {
		t.Fatalf("failed to write mismatch draft: %v", err)
	}
	out, exitCode, _ = executeCommandWithExit("add", "DifferentName", "-d", dir, "--file", mismatchPath, "--in-place", "--scope", "definition")
	if exitCode != 1 || !strings.Contains(out, "does not match --file") {
		t.Errorf("expected exit code 1 and mismatch error, got %d, out: %s", exitCode, out)
	}

	// 12. Re-running --in-place on an already formatted file should fail without modifying it
	beforeSecondRun, err := os.ReadFile(draftNoNamePath)
	if err != nil {
		t.Fatalf("failed to read formatted file: %v", err)
	}
	out, exitCode, _ = executeCommandWithExit("add", "--file", draftNoNamePath, "--in-place", "--scope", "definition")
	if exitCode != 1 || !strings.Contains(out, "already contains YAML frontmatter") {
		t.Errorf("expected exit code 1 and duplicate frontmatter error, got %d, out: %s", exitCode, out)
	}
	afterSecondRun, _ := os.ReadFile(draftNoNamePath)
	if string(afterSecondRun) != string(beforeSecondRun) {
		t.Errorf("expected file to remain unchanged when --in-place rejects duplicate frontmatter")
	}

	// 13. --in-place on a file with an unclosed leading '---' should fail
	malformedPath := filepath.Join(dir, "MalformedDraft.md")
	if err := os.WriteFile(malformedPath, []byte("---\nscope: definition\n# Missing close\n"), 0644); err != nil {
		t.Fatalf("failed to write malformed draft: %v", err)
	}
	out, exitCode, _ = executeCommandWithExit("add", "--file", malformedPath, "--in-place", "--scope", "definition")
	if exitCode != 1 || !strings.Contains(out, "no closing frontmatter delimiter") {
		t.Errorf("expected exit code 1 and unclosed delimiter error, got %d, out: %s", exitCode, out)
	}
}

func TestAddRejectsIgnoredFolders(t *testing.T) {
	dir := setupTestGraph(t)
	for _, name := range []string{"quizzes/New", "algebra/public/New", ".hidden/New"} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		out, exitCode, _ := executeCommandWithExit("add", name, "-d", dir, "--scope", "definition")
		if exitCode != 1 || !strings.Contains(out, "can't be a guide") {
			t.Errorf("add %s: exit code %d, output:\n%s", name, exitCode, out)
		}
		if _, err := os.Stat(path + ".md"); err == nil {
			t.Errorf("add %s wrote a file", name)
		}
	}
}

func TestAddAndRenameRejectExistingNames(t *testing.T) {
	dir := setupTestGraph(t)
	for name, content := range map[string]string{
		"sub/Broken.md":     "---\nscope: [\n---\n",
		"drafts/def 2.md":   "Text.\n",
		"drafts/Fine.md":    "Text.\n",
		"quizzes/Def 9.md":  "Notes.\n",
		"sub/Only Notes.md": "Notes.\n",
	} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	scope := []string{"--scope", "definition", "-d", dir}
	draft := func(name string) []string {
		return append([]string{"add", "--in-place", "--file", filepath.Join(dir, "drafts", name)}, scope...)
	}
	tests := []struct {
		args []string
		want string // part of the error, or empty if it should work
	}{
		{append([]string{"add", "other/Def 1"}, scope...), "guide 'Def 1' already exists in graph: "},
		{append([]string{"add", "other/def 1"}, scope...), "guide 'Def 1' already exists in graph, and names can't differ only by case: "},
		{append([]string{"add", "broken"}, scope...), "guide 'Broken' already exists"},
		{append([]string{"add", "only notes"}, scope...), "guide 'Only Notes' already exists"},
		{draft("def 2.md"), "guide 'Def 2' already exists"},
		{[]string{"rename", "Def 1", "DESC 1", "-d", dir}, `Guide ID "DESC 1" conflicts with existing guide "Desc 1"`},
		{[]string{"rename", "Def 1", "broken", "-d", dir}, `Guide ID "broken" conflicts with existing guide "Broken"`},

		{append([]string{"add", "Def 9"}, scope...), ""},
		{draft("Fine.md"), ""},
		{[]string{"rename", "Def 1", "DEF 1", "-d", dir}, ""},
	}
	for _, tt := range tests {
		before := readTree(t, dir)
		out, exitCode, _ := executeCommandWithExit(tt.args...)
		if tt.want == "" {
			if exitCode != 0 {
				t.Errorf("%v: exit code %d, output:\n%s", tt.args, exitCode, out)
			}
			continue
		}
		if exitCode != 1 || !strings.Contains(out, tt.want) {
			t.Errorf("%v: exit code %d, want %q in output:\n%s", tt.args, exitCode, tt.want, out)
		}
		if !maps.Equal(before, readTree(t, dir)) {
			t.Errorf("%v changed files", tt.args)
		}
	}
}
