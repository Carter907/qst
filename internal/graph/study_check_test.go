package graph

import (
	"slices"
	"strings"
	"testing"
)

func TestFindMissingGuides(t *testing.T) {
	dir := writeStudyGraph(t, map[string]string{
		"items.yaml":             "items:\n  - guide_id: Old Name\n  - guide_id: old name\n    title: Nope\n  - guide_id: ' Old Name '\n",
		"quizzes/unit/q.yml":     "items:\n  - guide_id: Gone\n  - id: a\n  - guide_id: ''\n  - guide_id: ~\nrelated_guides: [Old Name 2, Lost]\n",
		"quizzes/.draft.yaml":    "related_guides: [Hidden]\n",
		"curriculums/c.yaml":     "units:\n  - guides:\n      - Old Name\n      - id: Later\n        title: Nope\n      - Soon\n",
		"curriculums/empty.yaml": "",
	})
	guides, err := ParseGraph(dir)
	if err != nil {
		t.Fatal(err)
	}

	got, err := FindMissingGuides(dir, guides)
	want := []MissingGuide{
		{"items.yaml", 3, "old name"},
		{"quizzes/unit/q.yml", 2, "Gone"},
		{"quizzes/unit/q.yml", 6, "Lost"},
		{"curriculums/c.yaml", 4, "Later"},
		{"curriculums/c.yaml", 6, "Soon"},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("err = %v, got %v, want %v", err, got, want)
	}

	for _, name := range []string{"items.yaml", "quizzes/bad.yaml", "curriculums/bad.yaml"} {
		dir := writeStudyGraph(t, map[string]string{name: "items: [unclosed\n"})
		if _, err := FindMissingGuides(dir, guides); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("expected an error naming %s, got: %v", name, err)
		}
	}
}
