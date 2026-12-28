package graph

import (
	"slices"
	"strings"

	yaml "gopkg.in/yaml.v3"
)

// MissingGuide is a name in a study file that doesn't match any guide.
type MissingGuide struct {
	File string // slash-separated path in the graph
	Line int
	Name string
}

// InCurriculum reports whether a curriculum names the guide, where a missing one can be planned.
func (m MissingGuide) InCurriculum() bool {
	return strings.HasPrefix(m.File, "curriculums/")
}

// FindMissingGuides lists the names in study files that don't match any of the guides. It fails if a
// study file can't be read.
func FindMissingGuides(dirPath string, guides map[string]Guide) ([]MissingGuide, error) {
	files, err := loadStudyFiles(dirPath)
	if err != nil {
		return nil, err
	}
	var missing []MissingGuide
	for i := range files {
		names := files[i].guideNames()
		slices.SortStableFunc(names, func(a, b *yaml.Node) int { return a.Line - b.Line })
		for _, n := range names {
			name := strings.TrimSpace(n.Value)
			if _, exists := guides[name]; !exists && name != "" && n.Tag != "!!null" {
				missing = append(missing, MissingGuide{files[i].rel, n.Line, name})
			}
		}
	}
	return missing, nil
}
