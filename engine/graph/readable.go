package graph

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ReadableGuides holds the guides of a graph that can be read, and the reason each of the other files was skipped.
type ReadableGuides struct {
	Guides  map[string]GuideDetailDTO
	Skipped []SkippedGuide
}

// SkippedGuide is a guide file that LoadReadable left out.
type SkippedGuide struct {
	ID   string
	Path string
	Err  error
}

// SkipReason returns why a file with this guide ID was skipped, or nil if none was.
func (r *ReadableGuides) SkipReason(id string) error {
	for _, s := range r.Skipped {
		if s.ID == id {
			return s.Err
		}
	}
	return nil
}

// LoadReadable reads the guides of a graph and skips the files that have no frontmatter or can't be read. When several
// readable guides have the same ID, it skips all of them. IDs that differ only by case are different guides here.
//
// The folder doesn't need a manifest, but LoadReadable returns an error if it has one in an unsupported format.
func LoadReadable(dirPath string) (*ReadableGuides, error) {
	if _, data, err := findManifest(dirPath); err == nil {
		if err := checkFormat(data); err != nil {
			return nil, err
		}
	}

	root := filepath.Clean(dirPath)
	paths, err := guidePaths(root)
	if err != nil {
		return nil, err
	}

	res := &ReadableGuides{Guides: make(map[string]GuideDetailDTO, len(paths))}
	firstPath := make(map[string]string, len(paths))
	for _, path := range paths {
		id := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		guide, err := readGuide(root, path)
		if err == nil {
			first, seen := firstPath[id]
			if !seen {
				firstPath[id] = path
				res.Guides[id] = *guide
				continue
			}
			delete(res.Guides, id)
			err = fmt.Errorf("duplicate guide ID '%s': found in %s and %s", id, first, path)
		}
		res.Skipped = append(res.Skipped, SkippedGuide{ID: id, Path: path, Err: err})
	}
	return res, nil
}

// guidePaths returns the path of every guide file in a graph, sorted.
func guidePaths(root string) ([]string, error) {
	var paths []string
	err := WalkDir(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(rel)
		if info.IsDir() {
			if slash != "." && isIgnoredFolder(slash) {
				return filepath.SkipDir
			}
			return nil
		}
		if IsGuidePath(slash) {
			paths = append(paths, path)
		}
		return nil
	})
	slices.Sort(paths)
	return paths, err
}

// readGuide reads a guide file. It returns an error if the frontmatter is missing, empty or invalid.
func readGuide(root, path string) (*GuideDetailDTO, error) {
	guide, _, err := parseGuideFileTolerant(root, path)
	if err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", path, err)
	}
	if guide.ParseError != "" {
		return nil, errors.New(guide.ParseError)
	}
	if _, start, end := findFrontmatter([]byte(guide.RawContent)); start == end {
		return nil, fmt.Errorf("failed to parse %s: invalid or missing YAML frontmatter", path)
	}
	return guide, nil
}
