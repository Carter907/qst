package cmd

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Carter907/qst/engine/journal"
	"github.com/Carter907/qst/engine/practice"
)

func TestRenameMovesPersonalFiles(t *testing.T) {
	dir := setupTestGraph(t)
	writeGraphFiles(t, dir, map[string]string{
		"items.yaml":             "items:\n  - {id: a, guide_id: Def 1}\n  - {id: b, guide_id: Def 1}\n",
		"quizzes/one.yaml":       "title: One\nrelated_guides: [Def 1]\nitems:\n  - {id: q, guide_id: Def 1}\n",
		"curriculums/c.yaml":     "id: c\ntitle: C\nunits:\n  - {id: u1, title: U1, guides: [Def 1]}\n  - {id: u2, title: U2, guides: [Def 1, Def 2]}\n",
		".notes.json":            `{"notes": {"n": {"id": "n", "guide_id": "Def 1", "text": "Mine"}, "o": {"id": "o", "guide_id": "Def 2", "text": "Other"}}}`,
		".practice_history.json": `{"records": {"a": {"item_id": "a", "guide_id": "Def 1", "attempts": 2}, "b": {"item_id": "b", "guide_id": "Def 1", "attempts": 1}}, "curriculum_progress": {"c::u1::guide::Def 1": {"completed": true}}}`,
	})
	for _, args := range [][]string{
		{"link", "Def 2", "--prereq", "Def 1", "-d", dir},
		{"link", "Desc 1", "--subguide", "Def 1", "--segment", "3", "-d", dir},
		{"tour", "create", "Tour", "-d", dir},
		{"tour", "add", "Tour", "Def 1", "-d", dir},
	} {
		if out, err := executeCommand(args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}

	// 3 in the graph, 2 in items.yaml, 2 in the quiz and 2 units.
	out, exitCode, _ := executeCommandWithExit("rename", "Def 1", "New", "-d", dir)
	want := "Successfully renamed 'Def 1' to 'New' and updated 9 references.\nAlso updated 1 note and 2 practice records.\n"
	if exitCode != 0 || out != want {
		t.Errorf("exit code %d, output:\n%s\nwant:\n%s", exitCode, out, want)
	}

	if notes, err := journal.CountByGuide(dir); err != nil || !maps.Equal(notes, map[string]int{"New": 1, "Def 2": 1}) {
		t.Errorf("notes = %v, err = %v", notes, err)
	}
	if n, err := practice.CountRecordsForGuide(dir, "New"); err != nil || n != 2 {
		t.Errorf("practice records = %d, err = %v", n, err)
	}
	for path, content := range readTree(t, dir) {
		if strings.Contains(content, "Def 1") && filepath.Base(path) != "Desc 1.md" && filepath.Base(path) != "New.md" {
			t.Errorf("%s still names the old guide:\n%s", path, content)
		}
	}
	if history := readTree(t, dir)[filepath.Join(dir, ".practice_history.json")]; !strings.Contains(history, "c::u1::guide::New") {
		t.Errorf("the curriculum checkmark is gone:\n%s", history)
	}

	// Nothing personal names this guide, so there is no second line.
	out, exitCode, _ = executeCommandWithExit("rename", "Desc 1", "Desc 2", "-d", dir)
	if want := "Successfully renamed 'Desc 1' to 'Desc 2' and updated 0 references.\n"; exitCode != 0 || out != want {
		t.Errorf("exit code %d, output:\n%s", exitCode, out)
	}
}

func TestRenameRefusesWithoutChanges(t *testing.T) {
	tests := []struct {
		name, newName, file, content, want string
	}{
		{"same name", "Def 1", "", "", "identical to the current ID"},
		{"empty name", "", "", "", "cannot be empty"},
		{"name that Windows refuses", "CON", "", "", "CON"},
		{"damaged notes", "New", ".notes.json", "{", ".notes.json"},
		{"damaged practice history", "New", ".practice_history.json", "{", "can't read .practice_history.json"},
		{"damaged quiz", "New", "quizzes/one.yaml", "items: [", "one.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := setupTestGraph(t)
			if tt.file != "" {
				writeGraphFiles(t, dir, map[string]string{tt.file: tt.content})
			}
			before := readTree(t, dir)
			out, exitCode, _ := executeCommandWithExit("rename", "Def 1", tt.newName, "-d", dir)
			if exitCode != 1 || !strings.Contains(out, tt.want) || strings.Contains(out, "Successfully") {
				t.Errorf("exit code %d, want %q in output:\n%s", exitCode, tt.want, out)
			}
			if !maps.Equal(before, readTree(t, dir)) {
				t.Error("a refused rename changed files")
			}
		})
	}
}

// U+2028 ends a line for the YAML library, but not for most other programs. The guide to change is on the last line, so
// the library's line number is past the end of the file.
const lineSeparatorQuiz = "id: q\ntitle: \"One\u2028Two\"\nitems:\n  - {id: i, guide_id: Def 2, type: essay, prompt: P}\nrelated_guides:\n  - Def 2\n  - Def 1\n"

func TestRenameAfterLineSeparator(t *testing.T) {
	dir := setupTestGraph(t)
	writeGraphFiles(t, dir, map[string]string{"quizzes/one.yaml": lineSeparatorQuiz})
	out, exitCode, _ := executeCommandWithExit("rename", "Def 1", "New", "-d", dir)
	if exitCode != 0 || !strings.Contains(out, "updated 1 references") {
		t.Fatalf("exit code %d, output:\n%s", exitCode, out)
	}
	checkQuiz(t, dir, "One\u2028Two", "Def 2", "New")
}
