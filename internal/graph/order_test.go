package graph

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func TestBuildIndex_ListsGuidesInOrder(t *testing.T) {
	guides := map[string]Guide{"Base": {ID: "Base"}}
	var want []string
	for i := range 10 {
		id := fmt.Sprintf("Guide %d", i)
		want = append(want, id)
		guides[id] = Guide{ID: id, Metadata: GuideMetadata{
			Prerequisites: []string{"Base"},
			SubGuides:     []SubGuideRelation{{Guide: "Base"}},
		}}
	}

	idx := BuildIndex(guides, Manifest{})
	if got := idx.GetDependents("Base"); !slices.Equal(got, want) {
		t.Errorf("dependents = %v, want %v", got, want)
	}
	if got := idx.GetParentGuides("Base"); !slices.Equal(got, want) {
		t.Errorf("parent guides = %v, want %v", got, want)
	}
}

func TestTopologicalSort_SameOrderEveryTime(t *testing.T) {
	config := Manifest{Scopes: []string{"definition", "description"}}
	leaf := Guide{Metadata: GuideMetadata{Scope: "definition"}}
	parent := func(subs ...SubGuideRelation) Guide {
		return Guide{Body: "1\n2\n3\n", Metadata: GuideMetadata{Scope: "description", SubGuides: subs}}
	}

	tests := map[string]map[string]Guide{
		// P1 and P2 both cover A on line 1, but list it second and first.
		"parents disagree": {
			"A": leaf, "B": leaf, "C": leaf,
			"P1": parent(SubGuideRelation{"C", "2"}, SubGuideRelation{"A", "1"}),
			"P2": parent(SubGuideRelation{"A", "1"}),
			"P3": parent(SubGuideRelation{"B", "1"}),
		},
		// C comes before A in the parent, but B has no parent and sorts between them by name.
		"guide without a parent": {
			"A": leaf, "B": leaf, "C": leaf,
			"P": parent(SubGuideRelation{"C", "1"}, SubGuideRelation{"A", "2"}),
		},
	}
	for name, guides := range tests {
		t.Run(name, func(t *testing.T) {
			var first *LearningPath
			for i := range 100 {
				path, err := TopologicalSort(guides, config, PathOptions{IncludeSubguides: true})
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
