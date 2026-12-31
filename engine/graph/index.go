package graph

import (
	"maps"
	"slices"
)

// GraphIndex lists which guides and tours refer to each guide.
type GraphIndex struct {
	Dependents   map[string][]string // Guide ID -> incoming prereq guides (dependents)
	ParentGuides map[string][]string // Guide ID -> incoming subguides (parents)
	Tours        map[string][]string // Guide ID -> tour names containing this guide
}

// BuildIndex constructs a GraphIndex from a map of guides and the tours in the manifest.
func BuildIndex(guides map[string]GuideDetailDTO, manifest *GraphDTO) *GraphIndex {
	idx := &GraphIndex{
		Dependents:   make(map[string][]string, len(guides)),
		ParentGuides: make(map[string][]string, len(guides)),
		Tours:        make(map[string][]string),
	}

	// Visit guides by ID, so that the lists of dependents and parents are in the same order every time.
	for _, id := range slices.Sorted(maps.Keys(guides)) {
		guide := guides[id]
		for _, p := range guide.Prerequisites {
			if _, exists := guides[p]; exists {
				idx.Dependents[p] = append(idx.Dependents[p], id)
			}
		}
		for _, s := range guide.SubGuides {
			if _, exists := guides[s.Guide]; exists {
				idx.ParentGuides[s.Guide] = append(idx.ParentGuides[s.Guide], id)
			}
		}
	}

	for _, tour := range manifest.Tours {
		for _, g := range tour.Guides {
			if _, exists := guides[g]; exists {
				idx.Tours[g] = append(idx.Tours[g], tour.Name)
			}
		}
	}

	return idx
}

// GetDependents returns guides that have targetID as a prerequisite.
func (idx *GraphIndex) GetDependents(targetID string) []string {
	if idx == nil || idx.Dependents == nil {
		return nil
	}
	return idx.Dependents[targetID]
}

// GetParentGuides returns guides that have targetID as a subguide.
func (idx *GraphIndex) GetParentGuides(targetID string) []string {
	if idx == nil || idx.ParentGuides == nil {
		return nil
	}
	return idx.ParentGuides[targetID]
}

// GetTours returns tour names containing targetID.
func (idx *GraphIndex) GetTours(targetID string) []string {
	if idx == nil || idx.Tours == nil {
		return nil
	}
	return idx.Tours[targetID]
}
