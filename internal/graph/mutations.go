package graph

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	yaml "gopkg.in/yaml.v3"
)

// CreateGuide writes a new markdown guide file with YAML frontmatter and body content.
func CreateGuide(path string, meta GuideMetadata, body string) error {
	normalizeMetadataSlices(&meta)
	metaBytes, err := yaml.Marshal(&meta)
	if err != nil {
		return fmt.Errorf("failed to marshal frontmatter: %w", err)
	}
	content := fmt.Sprintf("---\n%s---\n\n%s", string(metaBytes), body)
	return os.WriteFile(path, []byte(content), 0o644)
}

// DefaultManifest returns a starter Manifest configuration.
func DefaultManifest(strictCoverage bool) Manifest {
	return Manifest{
		Format:           newGraphFormat,
		Title:            "Your New Knowledge",
		Description:      "What can you say about this knowledge?",
		Scopes:           []string{"definition", "description", "explanation", "lesson"},
		RelaxedSubguides: false,
		RequireSubguides: true,
		StrictCoverage:   strictCoverage,
		Tours:            []TourConfig{},
	}
}

// WriteStarterGuide creates a sample starter.md guide at the given path.
func WriteStarterGuide(path string) error {
	meta := GuideMetadata{
		Scope: "definition",
		Tags:  []string{"example"},
	}
	body := "## Starter Guide\n\nThis is an example guide. Replace this content with your own knowledge!\n"
	return CreateGuide(path, meta, body)
}

// LinkGuides adds prerequisites and subguide relations to the guide at the given path in one write.
// Existing prerequisites are kept as they are, and an existing subguide gets the new segment.
func LinkGuides(path string, prereqs []string, subGuides []SubGuideRelation) error {
	guide, err := ParseGuide(path)
	if err != nil {
		return err
	}
	meta := guide.Metadata
	for _, prereq := range prereqs {
		if !slices.Contains(meta.Prerequisites, prereq) {
			meta.Prerequisites = append(meta.Prerequisites, prereq)
		}
	}
	for _, relation := range subGuides {
		i := slices.IndexFunc(meta.SubGuides, func(s SubGuideRelation) bool { return s.Guide == relation.Guide })
		if i >= 0 {
			meta.SubGuides[i] = relation
		} else {
			meta.SubGuides = append(meta.SubGuides, relation)
		}
	}
	return UpdateGuideMetadata(path, meta)
}

// UnlinkGuides removes prerequisites and subguide relations from the guide at the given path in
// one write. If any of them isn't linked, it returns an error and leaves the file unchanged.
func UnlinkGuides(path string, prereqs []string, subGuides []string) error {
	guide, err := ParseGuide(path)
	if err != nil {
		return err
	}
	meta := guide.Metadata
	for _, prereq := range prereqs {
		if !slices.Contains(meta.Prerequisites, prereq) {
			return fmt.Errorf("prerequisite '%s' not found in %s", prereq, guide.ID)
		}
		meta.Prerequisites = slices.DeleteFunc(meta.Prerequisites, func(p string) bool { return p == prereq })
	}
	for _, subGuide := range subGuides {
		matches := func(s SubGuideRelation) bool { return s.Guide == subGuide }
		if !slices.ContainsFunc(meta.SubGuides, matches) {
			return fmt.Errorf("subguide '%s' not found in %s", subGuide, guide.ID)
		}
		meta.SubGuides = slices.DeleteFunc(meta.SubGuides, matches)
	}
	return UpdateGuideMetadata(path, meta)
}

// AddTag adds a tag to the guide at the given path if not already present.
func AddTag(path string, tag string) error {
	guide, err := ParseGuide(path)
	if err != nil {
		return err
	}
	if slices.Contains(guide.Metadata.Tags, tag) {
		return nil
	}
	guide.Metadata.Tags = append(guide.Metadata.Tags, tag)
	return UpdateGuideMetadata(path, guide.Metadata)
}

// RemoveTag removes a tag from the guide at the given path.
func RemoveTag(path string, tag string) error {
	guide, err := ParseGuide(path)
	if err != nil {
		return err
	}
	var updated []string
	found := false
	for _, t := range guide.Metadata.Tags {
		if t == tag {
			found = true
			continue
		}
		updated = append(updated, t)
	}
	if !found {
		return fmt.Errorf("tag '%s' not found in %s", tag, guide.ID)
	}
	guide.Metadata.Tags = updated
	return UpdateGuideMetadata(path, guide.Metadata)
}

// CreateTour adds a new tour to manifest.yaml.
func CreateTour(dirPath string, tour TourConfig) error {
	config, err := ParseConfig(dirPath)
	if err != nil {
		return err
	}
	for _, t := range config.Tours {
		if t.Name == tour.Name {
			return fmt.Errorf("tour '%s' already exists", tour.Name)
		}
	}
	if tour.Guides == nil {
		tour.Guides = []string{}
	}
	config.Tours = append(config.Tours, tour)
	return updateTours(dirPath, config.Tours)
}

// DeleteTour removes a tour from manifest.yaml.
func DeleteTour(dirPath string, tourName string) error {
	config, err := ParseConfig(dirPath)
	if err != nil {
		return err
	}
	var updated []TourConfig
	found := false
	for _, t := range config.Tours {
		if t.Name == tourName {
			found = true
			continue
		}
		updated = append(updated, t)
	}
	if !found {
		return fmt.Errorf("tour '%s' not found", tourName)
	}
	config.Tours = updated
	return updateTours(dirPath, config.Tours)
}

// AddGuideToTour appends a guide to a tour in manifest.yaml if not already present.
func AddGuideToTour(dirPath string, tourName string, guideID string) error {
	config, err := ParseConfig(dirPath)
	if err != nil {
		return err
	}
	tourIdx := -1
	for i, t := range config.Tours {
		if t.Name == tourName {
			tourIdx = i
			break
		}
	}
	if tourIdx == -1 {
		return fmt.Errorf("tour '%s' not found", tourName)
	}
	if slices.Contains(config.Tours[tourIdx].Guides, guideID) {
		return nil
	}
	config.Tours[tourIdx].Guides = append(config.Tours[tourIdx].Guides, guideID)
	return updateTours(dirPath, config.Tours)
}

// RemoveGuideFromTour removes a guide from a tour in manifest.yaml.
func RemoveGuideFromTour(dirPath string, tourName string, guideID string) error {
	config, err := ParseConfig(dirPath)
	if err != nil {
		return err
	}
	tourIdx := -1
	for i, t := range config.Tours {
		if t.Name == tourName {
			tourIdx = i
			break
		}
	}
	if tourIdx == -1 {
		return fmt.Errorf("tour '%s' not found", tourName)
	}
	var updated []string
	found := false
	for _, g := range config.Tours[tourIdx].Guides {
		if g == guideID {
			found = true
			continue
		}
		updated = append(updated, g)
	}
	if !found {
		return fmt.Errorf("guide '%s' not found in tour '%s'", guideID, tourName)
	}
	config.Tours[tourIdx].Guides = updated
	return updateTours(dirPath, config.Tours)
}

// collectAffectedGuides returns a deduplicated slice of guide IDs that reference targetID
// as either a prerequisite (dependents) or a subguide (parent guides) via GraphIndex.
func collectAffectedGuides(idx *GraphIndex, targetID string) []string {
	seen := make(map[string]bool)
	var affected []string
	for _, id := range idx.GetDependents(targetID) {
		if !seen[id] {
			seen[id] = true
			affected = append(affected, id)
		}
	}
	for _, id := range idx.GetParentGuides(targetID) {
		if !seen[id] {
			seen[id] = true
			affected = append(affected, id)
		}
	}
	return affected
}

// DeleteGuide removes a guide and prunes all incoming references across prerequisites, subguides, manifest tours,
// quizzes and curriculums. Practice questions in items.yaml are removed only if withQuestions is set.
// It returns the total number of references pruned, and what it found in the study files.
func DeleteGuide(dirPath string, guideID string, withQuestions bool) (int, StudyRefs, error) {
	res, err := ParseGraphLenient(dirPath)
	if err != nil {
		return 0, StudyRefs{}, fmt.Errorf("error parsing graph: %w", err)
	}

	if pe := res.ErrorForID(guideID); pe != nil {
		return 0, StudyRefs{}, pe.Err
	}

	guides := res.Guides
	targetGuide, exists := guides[guideID]
	if !exists {
		return 0, StudyRefs{}, fmt.Errorf("guide '%s' does not exist in graph", guideID)
	}
	studyChanges, study, err := planStudyDelete(dirPath, guideID, withQuestions)
	if err != nil {
		return 0, StudyRefs{}, err
	}

	config, cfgErr := ParseConfig(dirPath)
	idx := BuildIndex(guides, config)
	prunedCount := 0

	for _, id := range collectAffectedGuides(idx, guideID) {
		if id == guideID {
			continue
		}
		g := guides[id]
		meta := g.Metadata
		needsUpdate := false

		// Prune from prerequisites
		var updatedPrereqs []string
		for _, p := range meta.Prerequisites {
			if p == guideID {
				needsUpdate = true
				prunedCount++
			} else {
				updatedPrereqs = append(updatedPrereqs, p)
			}
		}
		if needsUpdate {
			meta.Prerequisites = updatedPrereqs
		}

		// Prune from subguides
		var updatedSubs []SubGuideRelation
		subUpdated := false
		for _, s := range meta.SubGuides {
			if s.Guide == guideID {
				subUpdated = true
				prunedCount++
			} else {
				updatedSubs = append(updatedSubs, s)
			}
		}
		if subUpdated {
			meta.SubGuides = updatedSubs
			needsUpdate = true
		}

		if needsUpdate {
			if err := UpdateGuideMetadata(g.Path, meta); err != nil {
				return prunedCount, StudyRefs{}, fmt.Errorf("failed to update guide '%s': %w", id, err)
			}
		}
	}

	// Prune from tours in manifest.yaml
	if cfgErr == nil && len(idx.GetTours(guideID)) > 0 {
		configUpdated := false
		for i, tour := range config.Tours {
			var updatedTourGuides []string
			for _, g := range tour.Guides {
				if g == guideID {
					configUpdated = true
					prunedCount++
				} else {
					updatedTourGuides = append(updatedTourGuides, g)
				}
			}
			config.Tours[i].Guides = updatedTourGuides
		}
		if configUpdated {
			if err := updateTours(dirPath, config.Tours); err != nil {
				return prunedCount, StudyRefs{}, fmt.Errorf("failed to update manifest: %w", err)
			}
		}
	}

	// Remove file from disk
	if err := os.Remove(targetGuide.Path); err != nil {
		return prunedCount, StudyRefs{}, fmt.Errorf("failed to remove guide file: %w", err)
	}

	if err := writeStudyChanges(studyChanges); err != nil {
		return prunedCount, StudyRefs{}, fmt.Errorf("deleted the guide, but failed to update study files: %w", err)
	}
	return prunedCount + study.Pruned(), study, nil
}

// RenameGuide renames a guide and cascades updates across all incoming prerequisites,
// subguides, manifest tours, and study files. It also renames the guide markdown file on disk.
// It returns the total number of references updated, or an error.
func RenameGuide(dirPath string, oldID string, newID string) (int, error) {
	res, err := ParseGraphLenient(dirPath)
	if err != nil {
		return 0, fmt.Errorf("error parsing graph: %w", err)
	}

	if pe := res.ErrorForID(oldID); pe != nil {
		return 0, pe.Err
	}
	if pe := res.ErrorForID(newID); pe != nil {
		return 0, pe.Err
	}

	guides := res.Guides
	targetGuide, exists := guides[oldID]
	if !exists {
		return 0, fmt.Errorf("guide '%s' does not exist in graph", oldID)
	}
	if _, exists := guides[newID]; exists {
		return 0, fmt.Errorf("guide '%s' already exists in graph", newID)
	}
	if err := CheckNewName(dirPath, newID, targetGuide.Path); err != nil {
		return 0, err
	}
	studyChanges, studyCount, err := planStudyRename(dirPath, oldID, newID)
	if err != nil {
		return 0, err
	}

	config, cfgErr := ParseConfig(dirPath)
	idx := BuildIndex(guides, config)
	updatedCount := 0

	for _, id := range collectAffectedGuides(idx, oldID) {
		guide := guides[id]
		needsUpdate := false
		meta := guide.Metadata

		for i, p := range meta.Prerequisites {
			if p == oldID {
				meta.Prerequisites[i] = newID
				needsUpdate = true
			}
		}

		for i, s := range meta.SubGuides {
			if s.Guide == oldID {
				meta.SubGuides[i].Guide = newID
				needsUpdate = true
			}
		}

		if needsUpdate {
			if err := UpdateGuideMetadata(guide.Path, meta); err != nil {
				return updatedCount, fmt.Errorf("failed to update guide '%s': %w", guide.ID, err)
			}
			updatedCount++
		}
	}

	// Update references in manifest.yaml tours
	if cfgErr == nil && len(idx.GetTours(oldID)) > 0 {
		configUpdated := false
		for i, tour := range config.Tours {
			for j, g := range tour.Guides {
				if g == oldID {
					config.Tours[i].Guides[j] = newID
					configUpdated = true
					updatedCount++
				}
			}
		}
		if configUpdated {
			if err := updateTours(dirPath, config.Tours); err != nil {
				return updatedCount, fmt.Errorf("failed to update manifest: %w", err)
			}
		}
	}

	// Rename file on disk
	newPath := filepath.Join(filepath.Dir(targetGuide.Path), newID+".md")
	if err := os.Rename(targetGuide.Path, newPath); err != nil {
		return updatedCount, fmt.Errorf("failed to rename file: %w", err)
	}

	if err := writeStudyChanges(studyChanges); err != nil {
		return updatedCount, fmt.Errorf("renamed the guide, but failed to update study files: %w", err)
	}
	return updatedCount + studyCount, nil
}
