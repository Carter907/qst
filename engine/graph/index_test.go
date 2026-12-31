package graph

import (
	"fmt"
	"slices"
	"testing"
)

func TestGraphIndexAndAnalytics(t *testing.T) {
	guides := map[string]GuideDetailDTO{
		"A": {
			ID:            "A",
			Scope:         "lesson",
			Prerequisites: []string{},
			SubGuides: []SubGuideDTO{
				{Guide: "B"},
			},
		},
		"B": {
			ID:            "B",
			Scope:         "explanation",
			Prerequisites: []string{},
			SubGuides: []SubGuideDTO{
				{Guide: "C"},
			},
		},
		"C": {
			ID:            "C",
			Scope:         "definition",
			Prerequisites: []string{"D"},
		},
		"D": {
			ID:            "D",
			Scope:         "definition",
			Prerequisites: []string{},
		},
		"Orphan": {
			ID:    "Orphan",
			Scope: "definition",
		},
	}

	manifest := &GraphDTO{
		Tours: []TourDTO{
			{Name: "Tour1", Guides: []string{"A", "B"}},
		},
	}

	idx := BuildIndex(guides, manifest)

	// Inverted lookup tests
	dependents := idx.GetDependents("D")
	if len(dependents) != 1 || dependents[0] != "C" {
		t.Errorf("expected dependents of D to be [C], got %v", dependents)
	}

	parents := idx.GetParentGuides("B")
	if len(parents) != 1 || parents[0] != "A" {
		t.Errorf("expected parent guides of B to be [A], got %v", parents)
	}

	tours := idx.GetTours("A")
	if len(tours) != 1 || tours[0] != "Tour1" {
		t.Errorf("expected tours for A to be [Tour1], got %v", tours)
	}

	// Analytics tests
	chain := LongestPrerequisiteChain(guides)
	if len(chain) != 2 || chain[0] != "D" || chain[1] != "C" {
		t.Errorf("expected longest prereq chain [D, C], got %v", chain)
	}

	depth := MaxSubguideDepth(guides)
	if depth != 3 { // A -> B -> C = 3 levels
		t.Errorf("expected max subguide depth 3, got %d", depth)
	}
}

func TestBuildIndex_ListsGuidesInOrder(t *testing.T) {
	guides := map[string]GuideDetailDTO{"Base": {ID: "Base"}}
	var want []string
	for i := range 10 {
		id := fmt.Sprintf("Guide %d", i)
		want = append(want, id)
		guides[id] = GuideDetailDTO{ID: id, Prerequisites: []string{"Base"},
			SubGuides: []SubGuideDTO{{Guide: "Base"}}}
	}

	idx := BuildIndex(guides, &GraphDTO{})
	if got := idx.GetDependents("Base"); !slices.Equal(got, want) {
		t.Errorf("dependents = %v, want %v", got, want)
	}
	if got := idx.GetParentGuides("Base"); !slices.Equal(got, want) {
		t.Errorf("parent guides = %v, want %v", got, want)
	}
}

func TestAnalytics_SameAnswerEveryTime(t *testing.T) {
	guides := map[string]GuideDetailDTO{
		"A": {}, "B": {Prerequisites: []string{"A"}},
		"C": {}, "D": {Prerequisites: []string{"C"}},
		"E": {SubGuides: []SubGuideDTO{{Guide: "F"}}},
		"F": {SubGuides: []SubGuideDTO{{Guide: "G"}}},
		"G": {SubGuides: []SubGuideDTO{{Guide: "E"}, {Guide: "A"}}},
	}
	wantDepth := MaxSubguideDepth(guides)
	for range 100 {
		if got := LongestPrerequisiteChain(guides); !slices.Equal(got, []string{"A", "B"}) {
			t.Fatalf("longest chain = %v, want [A B]", got)
		}
		if got := MaxSubguideDepth(guides); got != wantDepth {
			t.Fatalf("depth = %d, then %d", wantDepth, got)
		}
	}
}
