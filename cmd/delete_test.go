package cmd

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Carter907/qst/engine/practice"
	"github.com/Carter907/qst/internal/graph"
	"gopkg.in/yaml.v3"
)

func TestDeleteCommand(t *testing.T) {
	dir := setupTestGraph(t)

	// Setup: link Def 1 as subguide to Desc 1, add Def 1 to a tour
	_, err := executeCommand("link", "Desc 1", "-d", dir, "--subguide", "Def 1", "--segment", "3-3")
	if err != nil {
		t.Fatalf("link subguide failed: %v", err)
	}
	_, err = executeCommand("link", "Def 2", "-d", dir, "--prereq", "Def 1")
	if err != nil {
		t.Fatalf("link prereq failed: %v", err)
	}

	// Create and add to tour
	_, err = executeCommand("tour", "create", "Sample Tour", "-d", dir)
	if err != nil {
		t.Fatalf("tour create failed: %v", err)
	}
	_, err = executeCommand("tour", "add", "Sample Tour", "Def 1", "Def 2", "-d", dir)
	if err != nil {
		t.Fatalf("tour add failed: %v", err)
	}

	// 1. Dry run preview
	outDry, exitCode, _ := executeCommandWithExit("delete", "Def 1", "-d", dir, "--dry-run")
	if exitCode != 0 {
		t.Fatalf("delete dry-run failed with code %d: %s", exitCode, outDry)
	}
	if !strings.Contains(outDry, "Dry run: Would delete 'Def 1'") || !strings.Contains(outDry, "References to prune (3 total)") {
		t.Errorf("unexpected dry-run output:\n%s", outDry)
	}
	if _, err := os.Stat(filepath.Join(dir, "Def 1.md")); os.IsNotExist(err) {
		t.Fatalf("dry run deleted the file unexpectedly!")
	}

	// 2. Perform actual deletion
	outDel, exitCode, err := executeCommandWithExit("delete", "Def 1", "-d", dir)
	if err != nil || exitCode != 0 {
		t.Fatalf("delete failed: %v (code %d, out: %s)", err, exitCode, outDel)
	}
	if !strings.Contains(outDel, "Successfully deleted guide 'Def 1' and pruned 3 references.") {
		t.Errorf("unexpected delete output:\n%s", outDel)
	}

	// Verify file is removed
	if _, err := os.Stat(filepath.Join(dir, "Def 1.md")); !os.IsNotExist(err) {
		t.Errorf("expected Def 1.md to be deleted, but it still exists")
	}

	// Verify references pruned in Def 2
	def2, _ := graph.ParseGuide(filepath.Join(dir, "Def 2.md"))
	if len(def2.Metadata.Prerequisites) != 0 {
		t.Errorf("expected Def 1 pruned from Def 2 prereqs, got: %v", def2.Metadata.Prerequisites)
	}

	// Verify references pruned in Desc 1
	desc1, _ := graph.ParseGuide(filepath.Join(dir, "Desc 1.md"))
	if len(desc1.Metadata.SubGuides) != 0 {
		t.Errorf("expected Def 1 pruned from Desc 1 subguides, got: %v", desc1.Metadata.SubGuides)
	}

	// Verify references pruned in manifest tour
	cfg, _ := graph.ParseConfig(dir)
	if len(cfg.Tours[0].Guides) != 1 || cfg.Tours[0].Guides[0] != "Def 2" {
		t.Errorf("expected Def 1 pruned from tour, got: %v", cfg.Tours[0].Guides)
	}

	// Verify graph still validates
	outVal, exitCode, err := executeCommandWithExit("validate", dir)
	if err != nil || exitCode != 0 {
		t.Fatalf("graph failed validation after delete: %v (code %d, out: %s)", err, exitCode, outVal)
	}
}

func TestDeleteReportsQuestions(t *testing.T) {
	dir := setupTestGraph(t)
	writeGraphFiles(t, dir, map[string]string{
		"items.yaml":       "items:\n  - {id: a, guide_id: Def 1}\n  - {id: b, guide_id: Def 2}\n",
		"quizzes/one.yaml": "related_guides: [Def 1, Def 2]\n",
	})
	run := func(want string, args ...string) {
		t.Helper()
		out, exitCode, _ := executeCommandWithExit(append([]string{"delete", "-d", dir}, args...)...)
		if exitCode != 0 || !strings.Contains(out, want) {
			t.Errorf("%v: exitCode=%d, expected %q in output:\n%s", args, exitCode, want, out)
		}
	}

	before := readTree(t, dir)
	run("Quizzes and curriculums: quizzes/one.yaml (1)\nQuestions to keep, which would still name the guide: items.yaml (1)\n", "Def 1", "--dry-run")
	run("Practice questions to remove from items.yaml: 1\n", "Def 1", "--dry-run", "--with-questions")
	if after := readTree(t, dir); !maps.Equal(before, after) {
		t.Errorf("a dry run changed files: %v", after)
	}

	run("pruned 1 references.\nKept questions that still name 'Def 1': items.yaml (1)\n", "Def 1", "--with-questions=false")
	run("pruned 1 references.\nRemoved 1 of its practice questions from items.yaml.\n", "Def 2", "--with-questions")
}

// deleteOutput checks what a delete prints, first with --dry-run, which must not change anything.
func deleteOutput(t *testing.T, dir string, wantDry, wantDone string, args ...string) {
	t.Helper()
	args = append([]string{"delete", "-d", dir}, args...)
	before := readTree(t, dir)
	out, exitCode, _ := executeCommandWithExit(append(args, "--dry-run")...)
	if exitCode != 0 || !strings.HasSuffix(out, wantDry) {
		t.Errorf("dry run: exit code %d, output:\n%s\nwant at the end:\n%s", exitCode, out, wantDry)
	}
	if !maps.Equal(before, readTree(t, dir)) {
		t.Error("a dry run changed files")
	}
	out, exitCode, _ = executeCommandWithExit(append(args, "--dry-run=false")...)
	if exitCode != 0 || out != wantDone {
		t.Errorf("exit code %d, output:\n%s\nwant:\n%s", exitCode, out, wantDone)
	}
}

func TestDeleteExplainsKeptQuestions(t *testing.T) {
	const (
		items = "items:\n  - {id: a, guide_id: Def 1, type: essay, prompt: P}\n"
		quiz  = "title: One\nitems:\n  - {id: q, guide_id: Def 1, type: essay, prompt: P}\n"
	)
	tests := []struct {
		name              string
		files             map[string]string
		withQuestions     string
		wantDry, wantDone string
		validateCode      int
	}{
		{
			"in items.yaml and a quiz", map[string]string{"items.yaml": items, "quizzes/one.yaml": quiz}, "false",
			"guide: items.yaml (1), quizzes/one.yaml (1)\nThe graph wouldn't pass 'qst validate' until the ones in items.yaml are moved to another guide or removed.\n",
			"Kept questions that still name 'Def 1': items.yaml (1), quizzes/one.yaml (1)\nTo use them again, change their guide_id to another guide.\n" +
				"The graph won't pass 'qst validate' until the ones in items.yaml are moved to another guide or removed.\n",
			1,
		},
		{
			"only in a quiz", map[string]string{"items.yaml": items, "quizzes/one.yaml": quiz}, "true",
			"items.yaml: 1\nQuestions to keep, which would still name the guide: quizzes/one.yaml (1)\n'qst validate' would warn about them until they are moved to another guide or removed.\n",
			"Removed 1 of its practice questions from items.yaml.\nKept questions that still name 'Def 1': quizzes/one.yaml (1)\n" +
				"To use them again, change their guide_id to another guide.\n'qst validate' warns about them until they are moved to another guide or removed.\n",
			0,
		},
		{"nowhere", map[string]string{"items.yaml": items}, "true", "Practice questions to remove from items.yaml: 1\n", "Removed 1 of its practice questions from items.yaml.\n", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := setupTestGraph(t)
			writeGraphFiles(t, dir, tt.files)
			deleteOutput(t, dir, tt.wantDry, "Successfully deleted guide 'Def 1' and pruned 0 references.\n"+tt.wantDone,
				"Def 1", "--with-questions="+tt.withQuestions)
			if out, exitCode, _ := executeCommandWithExit("validate", dir); exitCode != tt.validateCode {
				t.Errorf("validate: exit code %d, output:\n%s", exitCode, out)
			}
		})
	}
}

func TestDeleteReportsNewProblems(t *testing.T) {
	dir := setupTestGraph(t)
	writeGraphFiles(t, dir, map[string]string{
		"manifest.yaml": "title: T\nscopes: [definition, description]\nrequire_subguides: true\ntours: []\n",
	})
	if out, err := executeCommand("link", "Desc 1", "--subguide", "Def 1", "--segment", "3", "-d", dir); err != nil {
		t.Fatalf("link: %v\n%s", err, out)
	}
	const problem = "  • Non-leaf guide \"Desc 1\" (description) must declare at least one sub_guide (require_subguides is enabled)\n"
	deleteOutput(t, dir,
		"Problems this would add to the graph (1):\n"+problem+"The graph wouldn't pass 'qst validate' until they are fixed.\n",
		"Successfully deleted guide 'Def 1' and pruned 1 references.\nDeleting it added problems to the graph (1):\n"+problem+
			"The graph won't pass 'qst validate' until they are fixed.\n",
		"Def 1")
	if _, exitCode, _ := executeCommandWithExit("validate", dir); exitCode != 1 {
		t.Errorf("validate: exit code %d", exitCode)
	}
}

func TestDeleteBesideDamagedPersonalFiles(t *testing.T) {
	for _, name := range []string{".notes.json", ".practice_history.json"} {
		t.Run(name, func(t *testing.T) {
			dir := setupTestGraph(t)
			writeGraphFiles(t, dir, map[string]string{name: "{"})
			if name == ".practice_history.json" {
				before := readTree(t, dir)
				out, exitCode, _ := executeCommandWithExit("delete", "Def 1", "-d", dir, "--with-questions", "--dry-run=false")
				if exitCode != 1 || !strings.Contains(out, "practice history") || !maps.Equal(before, readTree(t, dir)) {
					t.Errorf("--with-questions: exit code %d, output:\n%s", exitCode, out)
				}
			}
			deleteOutput(t, dir, "(No incoming references found)\n", "Successfully deleted guide 'Def 1' and pruned 0 references.\n",
				"Def 1", "--with-questions=false")
			if got := readTree(t, dir)[filepath.Join(dir, name)]; got != "{" {
				t.Errorf("%s changed to %q", name, got)
			}
		})
	}
}

func TestDeletePracticeRecords(t *testing.T) {
	for _, withQuestions := range []bool{false, true} {
		dir := setupTestGraph(t)
		writeGraphFiles(t, dir, map[string]string{
			".practice_history.json": `{"records": {"a": {"item_id": "a", "guide_id": "Def 1", "attempts": 1}}}`,
		})
		flag, want := "--with-questions=false", 1
		if withQuestions {
			flag, want = "--with-questions=true", 0
		}
		if out, exitCode, _ := executeCommandWithExit("delete", "Def 1", "-d", dir, "--dry-run=false", flag); exitCode != 0 {
			t.Fatalf("exit code %d, output:\n%s", exitCode, out)
		}
		if n, err := practice.CountRecordsForGuide(dir, "Def 1"); err != nil || n != want {
			t.Errorf("%s: %d practice records left, want %d, err = %v", flag, n, want, err)
		}
	}
}

func TestDeleteUnusualQuizLayouts(t *testing.T) {
	tests := []struct{ name, quiz, title string }{
		{"after a line separator", lineSeparatorQuiz, "One\u2028Two"},
		{
			"after an alias in a flow list",
			"id: q\ntitle: &a Def 2\nrelated_guides: [*a, Def 1]\nitems:\n  - id: i\n    guide_id: Def 2\n    type: essay\n    prompt: P\n    tags: [[x]]\n",
			"Def 2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := setupTestGraph(t)
			writeGraphFiles(t, dir, map[string]string{"quizzes/one.yaml": tt.quiz})
			deleteOutput(t, dir, "Quizzes and curriculums: quizzes/one.yaml (1)\n",
				"Successfully deleted guide 'Def 1' and pruned 1 references.\n", "Def 1", "--with-questions=false")
			checkQuiz(t, dir, tt.title, "Def 2")
		})
	}
}

// checkQuiz checks the title and related guides of quizzes/one.yaml.
func checkQuiz(t *testing.T, dir string, title string, related ...string) {
	t.Helper()
	data := readTree(t, dir)[filepath.Join(dir, "quizzes", "one.yaml")]
	var quiz struct {
		Title         string   `yaml:"title"`
		RelatedGuides []string `yaml:"related_guides"`
	}
	if err := yaml.Unmarshal([]byte(data), &quiz); err != nil {
		t.Fatal(err)
	}
	if quiz.Title != title || !slices.Equal(quiz.RelatedGuides, related) {
		t.Errorf("quiz = %+v, want title %q and guides %v, file:\n%s", quiz, title, related, data)
	}
}
