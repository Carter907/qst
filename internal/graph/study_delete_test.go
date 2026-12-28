package graph

import (
	"maps"
	"reflect"
	"strings"
	"testing"
)

func TestDeleteUpdatesStudyFiles(t *testing.T) {
	const items = "# Mine\nitems:\n  # first\n  - id: a\n    guide_id: Old Name\n    prompt: |\n      Text\n\n      # not a comment\n# stray comment\n    title: T\n\n  # second\n  - id: b\n    guide_id: Old Name 2\n  - {id: c, guide_id: Old Name}\n"
	const itemsLeft = "# Mine\nitems:\n  # first\n\n  # second\n  - id: b\n    guide_id: Old Name 2\n"
	tests := []struct {
		name, file, before, after string
		withQuestions             bool
		pruned, removed, kept     int
	}{
		{"flow list, first", "quizzes/q.yaml", "related_guides: [Old Name, 'It''s, ok', B] # c\n", "related_guides: ['It''s, ok', B] # c\n", false, 1, 0, 0},
		{"flow list, middle", "quizzes/q.yaml", "related_guides: [A, Old Name, B]\n", "related_guides: [A, B]\n", false, 1, 0, 0},
		{"flow list, last two", "quizzes/q.yaml", "related_guides: [A, \"Old Name\", 'Old Name']\n", "related_guides: [A]\n", false, 2, 0, 0},
		{"flow list, first and last", "quizzes/q.yaml", "related_guides: [Old Name, A, Old Name]\n", "related_guides: [A]\n", false, 2, 0, 0},
		{"flow list, only one", "quizzes/q.yaml", "related_guides: [ Old Name ]\ntitle: Old Name\n", "related_guides: [  ]\ntitle: Old Name\n", false, 1, 0, 0},
		{"flow list over lines", "quizzes/q.yaml", "related_guides: [\n  A,\n  Old Name\n]\n", "related_guides: [\n  A\n]\n", false, 1, 0, 0},
		{"block list", "quizzes/q.yml", "related_guides:\n- A\n- Old Name # c\n- B\ntitle: T\n", "related_guides:\n- A\n- B\ntitle: T\n", false, 1, 0, 0},
		{"block list, only one", "quizzes/q.yaml", "related_guides: # c\n  - Old Name", "related_guides: [] # c\n", false, 1, 0, 0},
		{"windows line endings", "quizzes/q.yaml", "related_guides:\r\n  - Old Name\r\n  - A\r\n", "related_guides:\r\n  - A\r\n", false, 1, 0, 0},
		{
			"curriculum units", "curriculums/c.yaml",
			"units:\n  - id: u\n    guides:\n      - id: Old Name\n        optional: true\n      - {id: Old Name, note: \"a, }\"}\n      - A\n  - guides: [{id: A}, {id: Old Name, tags: [x, '}']}]\n",
			"units:\n  - id: u\n    guides:\n      - A\n  - guides: [{id: A}]\n", false, 3, 0, 0,
		},
		{"questions kept", "items.yaml", items, items, false, 0, 0, 2},
		{"questions removed", "items.yaml", items, itemsLeft, true, 0, 2, 0},
		{"all questions removed", "items.yaml", "items:\n  - guide_id: Old Name\n    id: a\n", "items: []\n", true, 0, 1, 0},
		{"quiz questions always kept", "quizzes/q.yaml", "items:\n  - guide_id: Old Name\n", "items:\n  - guide_id: Old Name\n", true, 0, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeStudyGraph(t, map[string]string{tt.file: tt.before})
			want := StudyRefs{QuestionsRemoved: tt.removed}
			if tt.pruned > 0 {
				want.Lists = []FileCount{{tt.file, tt.pruned}}
			}
			if tt.kept > 0 {
				want.QuestionsKept = []FileCount{{tt.file, tt.kept}}
			}

			preview, err := FindStudyRefs(dir, "Old Name", tt.withQuestions)
			if err != nil {
				t.Fatal(err)
			}
			count, refs, err := DeleteGuide(dir, "Old Name", tt.withQuestions)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(preview, want) || !reflect.DeepEqual(refs, want) {
				t.Errorf("preview = %+v, refs = %+v, want %+v", preview, refs, want)
			}
			if want := tt.pruned + 1; count != want { // and one prerequisite
				t.Errorf("count = %d, want %d", count, want)
			}
			if got := readStudyGraph(t, dir)[tt.file]; got != tt.after {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.after)
			}
		})
	}
}

func TestDeleteChangesNothingIfAStudyFileFails(t *testing.T) {
	for name, content := range map[string]string{
		"items.yaml":              "items: [unclosed\n",
		"curriculums/course.yaml": "units: {\n",
		// These can be read, but the entry can't be removed on its own.
		"quizzes/dash.yaml":   "related_guides:\n  -\n    Old Name\n",
		"quizzes/anchor.yaml": "related_guides:\n  - &g Old Name\n  - A\ntitle: *g\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeStudyGraph(t, map[string]string{"quizzes/a.yaml": "related_guides: [Old Name]\n", name: content})
			before := readStudyGraph(t, dir)
			if _, _, err := DeleteGuide(dir, "Old Name", false); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("expected an error naming %s, got: %v", name, err)
			}
			if after := readStudyGraph(t, dir); !maps.Equal(before, after) {
				t.Errorf("files changed: %v", after)
			}
		})
	}
}
