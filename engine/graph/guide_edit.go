package graph

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/Carter907/qst/engine/internal/atomicfile"
	"github.com/Carter907/qst/engine/internal/graphlock"
)

// LinkGuides adds prerequisites and sub-guides to a guide. If any link isn't allowed, it returns an error and saves
// nothing. A sub-guide that is already linked gets the new segment, or keeps its own if the new one is empty. It returns
// the sub-guide links as they were saved.
func LinkGuides(dirPath string, guideID string, prereqs []string, subGuides []SubGuideDTO) ([]SubGuideDTO, error) {
	var saved []SubGuideDTO
	err := editGuide(dirPath, guideID, func(e *guideEdit) (bool, error) {
		// Check each link against the graph with the earlier ones added.
		for _, prereq := range prereqs {
			if err := e.scan.guideProblem(prereq); err != nil {
				return false, err
			}
			if err := ValidatePrerequisiteLink(e.guides, e.manifest, guideID, prereq); err != nil {
				return false, err
			}
			guide := e.guides[guideID]
			guide.Prerequisites = withPrerequisite(guide.Prerequisites, prereq)
			e.guides[guideID] = guide
		}
		for _, link := range subGuides {
			if err := e.scan.guideProblem(link.Guide); err != nil {
				return false, err
			}
			guide := e.guides[guideID]
			if link.Segment == "" {
				if i := subGuideIndex(guide.SubGuides, link.Guide); i >= 0 {
					link.Segment = guide.SubGuides[i].Segment
				}
			}
			if err := ValidateSubGuideLink(e.guides, e.manifest, guideID, link.Guide, link.Segment); err != nil {
				return false, err
			}
			guide.SubGuides = withSubGuide(guide.SubGuides, link)
			e.guides[guideID] = guide
			saved = append(saved, link)
		}
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	return saved, nil
}

// UnlinkGuides removes prerequisites and sub-guides from a guide. If any of them isn't linked, it returns an error and
// saves nothing.
func UnlinkGuides(dirPath string, guideID string, prereqs []string, subGuides []string) error {
	return editGuide(dirPath, guideID, func(e *guideEdit) (bool, error) {
		guide := e.guides[guideID]
		for _, prereq := range prereqs {
			if !slices.Contains(guide.Prerequisites, prereq) {
				return false, fmt.Errorf("prerequisite '%s' not found in %s", prereq, guideID)
			}
			guide.Prerequisites = slices.DeleteFunc(guide.Prerequisites, func(p string) bool { return p == prereq })
		}
		for _, subGuide := range subGuides {
			if subGuideIndex(guide.SubGuides, subGuide) < 0 {
				return false, fmt.Errorf("subguide '%s' not found in %s", subGuide, guideID)
			}
			guide.SubGuides = slices.DeleteFunc(guide.SubGuides, func(s SubGuideDTO) bool { return s.Guide == subGuide })
		}
		e.guides[guideID] = guide
		return true, nil
	})
}

// AddTags adds the tags that a guide doesn't have yet.
func AddTags(dirPath string, guideID string, tags []string) error {
	return editGuide(dirPath, guideID, func(e *guideEdit) (bool, error) {
		guide := e.guides[guideID]
		changed := false
		for _, tag := range tags {
			if !slices.Contains(guide.Tags, tag) {
				guide.Tags = append(guide.Tags, tag)
				changed = true
			}
		}
		e.guides[guideID] = guide
		return changed, nil
	})
}

// RemoveTags removes tags from a guide. If the guide doesn't have one of them, it returns an error and saves nothing.
func RemoveTags(dirPath string, guideID string, tags []string) error {
	return editGuide(dirPath, guideID, func(e *guideEdit) (bool, error) {
		guide := e.guides[guideID]
		for _, tag := range tags {
			if !slices.Contains(guide.Tags, tag) {
				return false, fmt.Errorf("tag '%s' not found in %s", tag, guideID)
			}
			guide.Tags = slices.DeleteFunc(guide.Tags, func(t string) bool { return t == tag })
		}
		e.guides[guideID] = guide
		return len(tags) > 0, nil
	})
}

// guideEdit is the graph that a guide is edited in.
type guideEdit struct {
	manifest *GraphDTO
	scan     *graphScanResult
	guides   map[string]GuideDetailDTO // the guides without a problem, by ID
}

// editGuide locks the graph, lets change edit the metadata of e.guides[guideID], and saves only that if change reports
// true.
func editGuide(dirPath string, guideID string, change func(e *guideEdit) (bool, error)) error {
	unlock, err := graphlock.Lock(dirPath)
	if err != nil {
		return err
	}
	defer unlock()

	manifest, err := LoadManifest(dirPath)
	if err != nil {
		return err
	}
	scan, err := scanGraphDir(dirPath)
	if err != nil {
		return err
	}
	if err := scan.requireGuide(guideID); err != nil {
		return err
	}

	e := &guideEdit{manifest: manifest, scan: scan, guides: maps.Clone(scan.Guides)}
	maps.DeleteFunc(e.guides, func(id string, _ GuideDetailDTO) bool { return scan.guideProblem(id) != nil })
	if changed, err := change(e); err != nil || !changed {
		return err
	}

	guide := e.guides[guideID]
	data, err := editedGuide(guide)
	if err != nil {
		return err
	}
	if err := atomicfile.Write(guide.Path, data); err != nil {
		return fmt.Errorf("failed to save guide file: %w", err)
	}
	return nil
}

// editedGuide returns the file of a guide with its current metadata. Everything but the frontmatter keeps its bytes.
func editedGuide(guide GuideDetailDTO) ([]byte, error) {
	data, err := replaceFrontmatter([]byte(guide.RawContent), GuideMetadata{
		Prerequisites: guide.Prerequisites, SubGuides: guide.SubGuides, Scope: guide.Scope, Tags: guide.Tags,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to edit %s: %w", guide.Path, err)
	}
	return data, nil
}

// editedGuides returns the new contents, by path, of the guides with these IDs. It writes nothing.
func editedGuides(guides map[string]GuideDetailDTO, ids []string) (map[string][]byte, error) {
	files := make(map[string][]byte, len(ids))
	for _, id := range ids {
		data, err := editedGuide(guides[id])
		if err != nil {
			return nil, err
		}
		files[guides[id].Path] = data
	}
	return files, nil
}

// requireGuide returns an error if the graph has no guide with this ID, or it has a problem.
func (r *graphScanResult) requireGuide(id string) error {
	if err := r.guideProblem(id); err != nil {
		return err
	}
	if _, ok := r.Guides[id]; !ok {
		return fmt.Errorf("guide '%s' does not exist", id)
	}
	return nil
}

// guideProblem returns why a guide can't be edited or linked: its file can't be read, or several files have its ID. It
// returns nil for a guide that doesn't exist.
func (r *graphScanResult) guideProblem(id string) error {
	var files []string
	for _, file := range r.Duplicates[strings.ToLower(id)] {
		if path.Base(file) == id+".md" {
			files = append(files, file)
		}
	}
	if len(files) > 1 {
		return fmt.Errorf("duplicate guide ID '%s': found in %s", id, strings.Join(files, " and "))
	}
	for _, issue := range r.ParseIssues {
		if issue.GuideID == id {
			return errors.New(issue.Message)
		}
	}
	if guide, ok := r.Guides[id]; ok && !guide.HasFrontmatter {
		return fmt.Errorf("missing YAML frontmatter in %s", guide.Path)
	}
	return nil
}

func withPrerequisite(prereqs []string, id string) []string {
	return append(slices.Clone(prereqs), id)
}

// withSubGuide returns the links with one added, or changed if that sub-guide is already linked.
func withSubGuide(links []SubGuideDTO, link SubGuideDTO) []SubGuideDTO {
	links = slices.Clone(links)
	if i := subGuideIndex(links, link.Guide); i >= 0 {
		links[i] = link
		return links
	}
	return append(links, link)
}

func subGuideIndex(links []SubGuideDTO, id string) int {
	return slices.IndexFunc(links, func(s SubGuideDTO) bool { return s.Guide == id })
}

// ValidatePrerequisiteLink returns an error if a guide can't get this prerequisite.
func ValidatePrerequisiteLink(guides map[string]GuideDetailDTO, manifest *GraphDTO, sourceID string, prereqID string) error {
	source, exists := guides[sourceID]
	if !exists {
		return fmt.Errorf("guide '%s' does not exist", sourceID)
	}
	prereq, exists := guides[prereqID]
	if !exists {
		return fmt.Errorf("prerequisite guide '%s' does not exist", prereqID)
	}
	if sourceID == prereqID {
		return errors.New("guide cannot be a prerequisite of itself")
	}
	if source.Scope != prereq.Scope {
		return fmt.Errorf("guide '%s' (scope: '%s') has prerequisite '%s' with mismatched scope: '%s'. Horizontal edges must have exactly identical scope",
			sourceID, source.Scope, prereqID, prereq.Scope)
	}
	if slices.Contains(source.Prerequisites, prereqID) {
		return fmt.Errorf("prerequisite '%s' is already linked to '%s'", prereqID, sourceID)
	}

	source.Prerequisites = withPrerequisite(source.Prerequisites, prereqID)
	if err := checkAcyclicWith(guides, source, sourceID); err != nil {
		return fmt.Errorf("linking prerequisite '%s' to '%s' creates a cycle: %w", prereqID, sourceID, err)
	}
	return nil
}

// ValidateSubGuideLink returns an error if a guide can't get this sub-guide, or an existing link can't get this segment.
// An empty segment isn't checked. As for any guide, the parent's Body has no final newline and LineCount counts its lines.
func ValidateSubGuideLink(guides map[string]GuideDetailDTO, manifest *GraphDTO, parentID string, subID string, segment string) error {
	parent, exists := guides[parentID]
	if !exists {
		return fmt.Errorf("parent guide '%s' does not exist", parentID)
	}
	sub, exists := guides[subID]
	if !exists {
		return fmt.Errorf("subguide '%s' does not exist", subID)
	}
	if parentID == subID {
		return errors.New("guide cannot be a subguide of itself")
	}
	if err := checkSubGuideScope(manifest, parentID, parent.Scope, subID, sub.Scope); err != nil {
		return err
	}

	if segment != "" {
		resolved, err := parent.ResolveSegment(segment)
		if err != nil {
			return fmt.Errorf("invalid segment '%s': %w", segment, err)
		}
		for _, s := range resolved {
			if s.EndLine > parent.LineCount {
				return fmt.Errorf("segment end line %d exceeds parent guide body line count (%d)", s.EndLine, parent.LineCount)
			}
		}
	}

	parent.SubGuides = withSubGuide(parent.SubGuides, SubGuideDTO{Guide: subID, Segment: segment})
	if err := checkAcyclicWith(guides, parent, parentID); err != nil {
		return fmt.Errorf("linking subguide '%s' to '%s' creates a cycle: %w", subID, parentID, err)
	}
	return nil
}

func checkSubGuideScope(manifest *GraphDTO, parentID string, parentScope string, subID string, subScope string) error {
	parentLevel := slices.Index(manifest.Scopes, parentScope)
	if parentLevel < 0 {
		return fmt.Errorf("parent guide '%s' has invalid scope '%s'", parentID, parentScope)
	}
	subLevel := slices.Index(manifest.Scopes, subScope)
	if subLevel < 0 {
		return fmt.Errorf("subguide '%s' has invalid scope '%s'", subID, subScope)
	}
	if subLevel >= parentLevel {
		return fmt.Errorf("guide '%s' (scope: '%s') has sub_guide '%s' with invalid scope: '%s'. Sub-guides must have a strictly smaller scope",
			parentID, parentScope, subID, subScope)
	}
	if !manifest.RelaxedSubguides && parentLevel-subLevel != 1 {
		return fmt.Errorf("guide '%s' (scope: '%s') has sub_guide '%s' with scope: '%s', but relaxed_subguides is false. Sub-guides must be exactly one scope level below their parent",
			parentID, parentScope, subID, subScope)
	}
	return nil
}

// checkAcyclicWith runs checkAcyclic on the guides with one of them replaced.
func checkAcyclicWith(guides map[string]GuideDetailDTO, guide GuideDetailDTO, id string) error {
	guides = maps.Clone(guides)
	guides[id] = guide
	return checkAcyclic(guides)
}

// checkAcyclic returns an error that names the first cycle, following prerequisites and sub-guides together.
func checkAcyclic(guides map[string]GuideDetailDTO) error {
	done := make(map[string]bool, len(guides))
	var trail []string // from the first guide to the one being visited

	var visit func(id string) error
	visit = func(id string) error {
		if i := slices.Index(trail, id); i >= 0 {
			return fmt.Errorf("cycle detected in graph: %s", strings.Join(append(trail[i:], id), " -> "))
		}
		guide, exists := guides[id]
		if !exists || done[id] {
			return nil
		}
		trail = append(trail, id)
		for _, prereq := range guide.Prerequisites {
			if err := visit(prereq); err != nil {
				return err
			}
		}
		for _, sub := range guide.SubGuides {
			if err := visit(sub.Guide); err != nil {
				return err
			}
		}
		trail = trail[:len(trail)-1]
		done[id] = true
		return nil
	}

	for _, id := range slices.Sorted(maps.Keys(guides)) {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}
