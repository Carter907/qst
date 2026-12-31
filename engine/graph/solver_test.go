package graph

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTopologicalSort_Empty(t *testing.T) {
	guides := make(map[string]GuideDetailDTO)
	manifest := &GraphDTO{}
	path, err := TopologicalSort(guides, manifest, PathOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(path.Steps) != 0 {
		t.Fatalf("expected 0 steps, got %d", len(path.Steps))
	}
}

func TestTopologicalSort_LinearChain(t *testing.T) {
	guides := map[string]GuideDetailDTO{
		"A": {ID: "A", Scope: "definition"},
		"B": {ID: "B", Scope: "definition", Prerequisites: []string{"A"}},
		"C": {ID: "C", Scope: "definition", Prerequisites: []string{"B"}},
	}
	manifest := &GraphDTO{Scopes: []string{"definition"}}

	path, err := TopologicalSort(guides, manifest, PathOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"A", "B", "C"}
	if len(path.Steps) != len(expected) {
		t.Fatalf("expected %d steps, got %d", len(expected), len(path.Steps))
	}
	for i, step := range path.Steps {
		if step.GuideID != expected[i] {
			t.Errorf("step %d: expected %s, got %s", i+1, expected[i], step.GuideID)
		}
	}
}

func TestTopologicalSort_Diamond(t *testing.T) {
	guides := map[string]GuideDetailDTO{
		"A": {ID: "A", Scope: "definition"},
		"B": {ID: "B", Scope: "definition", Prerequisites: []string{"A"}},
		"C": {ID: "C", Scope: "definition", Prerequisites: []string{"A"}},
		"D": {ID: "D", Scope: "definition", Prerequisites: []string{"B", "C"}},
	}
	manifest := &GraphDTO{Scopes: []string{"definition"}}

	path, err := TopologicalSort(guides, manifest, PathOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if path.Steps[0].GuideID != "A" {
		t.Errorf("step 1: expected A, got %s", path.Steps[0].GuideID)
	}
	if path.Steps[3].GuideID != "D" {
		t.Errorf("step 4: expected D, got %s", path.Steps[3].GuideID)
	}
}

func TestTopologicalSort_SegmentNarrativeTieBreaking(t *testing.T) {
	// Parent guide P has two independent subguides S1 and S2.
	// S2 appears at line 5, S1 appears at line 20.
	// Even though S1 comes first alphabetically, S2 appears earlier in parent P text!
	guides := map[string]GuideDetailDTO{
		"S1": {ID: "S1", Scope: "definition"},
		"S2": {ID: "S2", Scope: "definition"},
		"P": {
			ID:    "P",
			Scope: "description",
			SubGuides: []SubGuideDTO{
				{Guide: "S2", Segment: "5-10"},
				{Guide: "S1", Segment: "20-30"},
			},
		},
	}
	manifest := &GraphDTO{Scopes: []string{"definition", "description"}}

	path, err := PrerequisitePath("P", guides, manifest, PathOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(path.Steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(path.Steps))
	}
	// S2 must come before S1 due to segment narrative line ordering!
	if path.Steps[0].GuideID != "S2" {
		t.Errorf("step 1: expected S2 (segment line 5), got %s", path.Steps[0].GuideID)
	}
	if path.Steps[1].GuideID != "S1" {
		t.Errorf("step 2: expected S1 (segment line 20), got %s", path.Steps[1].GuideID)
	}
	if path.Steps[2].GuideID != "P" {
		t.Errorf("step 3: expected P, got %s", path.Steps[2].GuideID)
	}
}

func TestPrerequisitePath_Isolation(t *testing.T) {
	guides := map[string]GuideDetailDTO{
		"Unrelated1": {ID: "Unrelated1", Scope: "definition"},
		"Unrelated2": {ID: "Unrelated2", Scope: "definition", Prerequisites: []string{"Unrelated1"}},
		"Root":       {ID: "Root", Scope: "definition"},
		"Middle":     {ID: "Middle", Scope: "definition", Prerequisites: []string{"Root"}},
		"Target":     {ID: "Target", Scope: "description", SubGuides: []SubGuideDTO{{Guide: "Middle"}}},
	}
	manifest := &GraphDTO{Scopes: []string{"definition", "description"}}

	path, err := PrerequisitePath("Target", guides, manifest, PathOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should only contain Root, Middle, and Target (3 guides)
	if len(path.Steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(path.Steps))
	}
	expected := []string{"Root", "Middle", "Target"}
	for i, step := range path.Steps {
		if step.GuideID != expected[i] {
			t.Errorf("step %d: expected %s, got %s", i+1, expected[i], step.GuideID)
		}
	}
}

func TestSubsequentPath(t *testing.T) {
	guides := map[string]GuideDetailDTO{
		"Base":  {ID: "Base", Scope: "definition"},
		"Next1": {ID: "Next1", Scope: "definition", Prerequisites: []string{"Base"}},
		"Next2": {ID: "Next2", Scope: "definition", Prerequisites: []string{"Next1"}},
		"Other": {ID: "Other", Scope: "definition"},
	}
	manifest := &GraphDTO{Scopes: []string{"definition"}}

	path, err := SubsequentPath("Base", guides, manifest, PathOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"Base", "Next1", "Next2"}
	if len(path.Steps) != len(expected) {
		t.Fatalf("expected %d steps, got %d", len(expected), len(path.Steps))
	}
	for i, step := range path.Steps {
		if step.GuideID != expected[i] {
			t.Errorf("step %d: expected %s, got %s", i+1, expected[i], step.GuideID)
		}
	}
}

func TestTopologicalSort_Cycle(t *testing.T) {
	guides := map[string]GuideDetailDTO{
		"A": {ID: "A", Scope: "definition", Prerequisites: []string{"B"}},
		"B": {ID: "B", Scope: "definition", Prerequisites: []string{"A"}},
	}
	manifest := &GraphDTO{Scopes: []string{"definition"}}

	_, err := TopologicalSort(guides, manifest, PathOptions{})
	if err == nil {
		t.Fatalf("expected cycle error, got nil")
	}
}

func TestPrerequisitePath_RealExamples(t *testing.T) {
	// Test against examples/C_programming
	cDir := filepath.Join("..", "..", "examples", "C_programming")
	ws, err := LoadFullStrict(cDir)
	if err != nil {
		t.Fatalf("failed to load C_programming: %v", err)
	}
	guides, manifest := ws.Guides, ws.Graph

	// 1. Path for Variables and Assignment
	path, err := PrerequisitePath("Variables and Assignment", guides, manifest, PathOptions{})
	if err != nil {
		t.Fatalf("failed to compute path for Variables and Assignment: %v", err)
	}
	if len(path.Steps) != 3 {
		t.Fatalf("expected 3 steps for Variables and Assignment, got %d", len(path.Steps))
	}
	if path.Steps[0].GuideID != "Variable" {
		t.Errorf("step 1: expected Variable, got %s", path.Steps[0].GuideID)
	}
	if path.Steps[1].GuideID != "Assignment" {
		t.Errorf("step 2: expected Assignment, got %s", path.Steps[1].GuideID)
	}
	if path.Steps[2].GuideID != "Variables and Assignment" {
		t.Errorf("step 3: expected Variables and Assignment, got %s", path.Steps[2].GuideID)
	}

	// 2. Global TopologicalSort across all guides
	allPath, err := TopologicalSort(guides, manifest, PathOptions{})
	if err != nil {
		t.Fatalf("failed global topological sort: %v", err)
	}
	if len(allPath.Steps) != len(guides) {
		t.Fatalf("expected %d steps in global sort, got %d", len(guides), len(allPath.Steps))
	}
	// Verify that in allPath, every prerequisite/subguide appears before its dependent
	seen := make(map[string]bool)
	for _, step := range allPath.Steps {
		g := guides[step.GuideID]
		for _, p := range g.Prerequisites {
			if !seen[p] {
				t.Errorf("guide %s appeared before its prerequisite %s", step.GuideID, p)
			}
		}
		for _, s := range g.SubGuides {
			if !seen[s.Guide] {
				t.Errorf("guide %s appeared before its subguide %s", step.GuideID, s.Guide)
			}
		}
		seen[step.GuideID] = true
	}
}

func TestTopologicalSort_ResilientSegmentNarrativeTieBreaking(t *testing.T) {
	manifest := &GraphDTO{
		Scopes: []string{"definition", "explanation"},
	}
	body := strings.Join([]string{
		"<!-- @second_id -->",
		"Appears earlier in body.",
		"<!-- /@second_id -->",
		"## First Alphabetically",
		"Appears later in body.",
	}, "\n")

	guides := map[string]GuideDetailDTO{
		"Parent": {
			ID:        "Parent",
			Body:      body,
			LineCount: 5,
			Scope:     "explanation",
			SubGuides: []SubGuideDTO{
				{Guide: "Alpha", Segment: "## First Alphabetically"},
				{Guide: "Zebra", Segment: "@second_id"},
			},
		},
		"Alpha": {ID: "Alpha", Scope: "definition"},
		"Zebra": {ID: "Zebra", Scope: "definition"},
	}

	path, err := PrerequisitePath("Parent", guides, manifest, PathOptions{})
	if err != nil {
		t.Fatalf("PrerequisitePath failed: %v", err)
	}
	if len(path.Steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(path.Steps))
	}
	// Zebra (@second_id at line 1) must precede Alpha (## First Alphabetically at line 4)
	if path.Steps[0].GuideID != "Zebra" || path.Steps[1].GuideID != "Alpha" || path.Steps[2].GuideID != "Parent" {
		t.Fatalf("unexpected order: %v -> %v -> %v", path.Steps[0].GuideID, path.Steps[1].GuideID, path.Steps[2].GuideID)
	}
}

func TestTopologicalSort_SameOrderEveryTime(t *testing.T) {
	manifest := &GraphDTO{Scopes: []string{"definition", "description"}}
	leaf := GuideDetailDTO{Scope: "definition"}
	parent := func(subs ...SubGuideDTO) GuideDetailDTO {
		return GuideDetailDTO{Body: "1\n2\n3", Scope: "description", SubGuides: subs}
	}

	tests := map[string]map[string]GuideDetailDTO{
		"scopes that aren't in the manifest": {
			"A": {Scope: "x"}, "B": {Scope: "y"}, "C": {Scope: "z"}, "D": {},
		},
		// P1 and P2 both cover A on line 1, but list it second and first.
		"parents disagree": {
			"A": leaf, "B": leaf, "C": leaf,
			"P1": parent(SubGuideDTO{"C", "2"}, SubGuideDTO{"A", "1"}),
			"P2": parent(SubGuideDTO{"A", "1"}),
			"P3": parent(SubGuideDTO{"B", "1"}),
		},
		// C comes before A in the parent, but B has no parent and sorts between them by name.
		"guide without a parent": {
			"A": leaf, "B": leaf, "C": leaf,
			"P": parent(SubGuideDTO{"C", "1"}, SubGuideDTO{"A", "2"}),
		},
	}
	for name, guides := range tests {
		t.Run(name, func(t *testing.T) {
			var first *LearningPath
			for i := range 100 {
				path, err := TopologicalSort(guides, manifest, PathOptions{})
				if err != nil {
					t.Fatal(err)
				}
				if first == nil {
					first = path
				} else if !reflect.DeepEqual(path, first) {
					t.Fatalf("run %d gave a different path:\n%+v\n%+v", i+1, path.Steps, first.Steps)
				}
			}
		})
	}
}

// qst path prints this, so names and empty fields matter to anything that reads it.
func TestLearningPath_JSON(t *testing.T) {
	manifest := &GraphDTO{Scopes: []string{"definition", "description"}}
	guides := map[string]GuideDetailDTO{
		"A": {Scope: "definition"},
		"B": {Scope: "definition", Prerequisites: []string{"A"}},
		"P": {Scope: "description", Body: "1\n2\n3", SubGuides: []SubGuideDTO{{Guide: "B", Segment: "2-3"}}},
	}
	path, err := PrerequisitePath("P", guides, manifest, PathOptions{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(path)
	if err != nil {
		t.Fatal(err)
	}

	a := `{"index":1,"guide_id":"A","scope":"definition","scope_level":1,"required_by":["B"]}`
	b := `{"index":2,"guide_id":"B","scope":"definition","scope_level":1,"segment_start":2,"dependencies":["A"],"required_by":["P"]}`
	p := `{"index":3,"guide_id":"P","scope":"description","scope_level":2,"dependencies":["B"]}`
	want := `{"target":"P","steps":[` + a + "," + b + "," + p + `],"scopes":[` +
		`{"scope":"definition","scope_level":1,"guides":[` + a + "," + b + `]},` +
		`{"scope":"description","scope_level":2,"guides":[` + p + `]}]}`
	if string(got) != want {
		t.Errorf("JSON =\n%s\nwant\n%s", got, want)
	}
}

func TestPathOptions(t *testing.T) {
	manifest := &GraphDTO{Scopes: []string{"definition", "description"}}
	guides := map[string]GuideDetailDTO{
		"A": {Scope: "definition"},
		"B": {Scope: "definition", Prerequisites: []string{"A"}},
		"C": {Scope: "definition", Prerequisites: []string{"B"}},
		"P": {Scope: "description", SubGuides: []SubGuideDTO{{Guide: "B"}}},
	}
	tests := []struct {
		name   string
		find   func(string, map[string]GuideDetailDTO, *GraphDTO, PathOptions) (*LearningPath, error)
		target string
		opts   PathOptions
		want   string
	}{
		{"before", PrerequisitePath, "P", PathOptions{}, "A B P"},
		{"before, direct", PrerequisitePath, "P", PathOptions{DirectOnly: true}, "B P"},
		{"before, prerequisites only", PrerequisitePath, "P", PathOptions{PrereqsOnly: true}, "P"},
		{"after", SubsequentPath, "A", PathOptions{}, "A B C P"},
		{"after, direct", SubsequentPath, "A", PathOptions{DirectOnly: true}, "A B"},
		{"after, prerequisites only", SubsequentPath, "A", PathOptions{PrereqsOnly: true}, "A B C"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path, err := tt.find(tt.target, guides, manifest, tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			var ids []string
			for _, step := range path.Steps {
				ids = append(ids, step.GuideID)
			}
			if got := strings.Join(ids, " "); got != tt.want {
				t.Errorf("path = %q, want %q", got, tt.want)
			}
			if _, err := tt.find("Missing", guides, manifest, tt.opts); err == nil {
				t.Error("no error for a guide that doesn't exist")
			}
		})
	}
}
