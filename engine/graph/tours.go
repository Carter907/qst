package graph

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Carter907/qst/engine/internal/graphlock"
)

// CreateTour adds a tour to the manifest.
func CreateTour(dirPath string, tour TourDTO) error {
	return editTours(dirPath, func(m *GraphDTO) (bool, error) {
		// Validation ignores the spaces around names, so tours can't differ only in those.
		name := strings.TrimSpace(tour.Name)
		if name == "" {
			return false, errors.New("tour name cannot be empty")
		}
		if slices.ContainsFunc(m.Tours, func(t TourDTO) bool { return strings.TrimSpace(t.Name) == name }) {
			return false, fmt.Errorf("tour '%s' already exists", tour.Name)
		}
		m.Tours = append(m.Tours, tour)
		return true, nil
	})
}

// DeleteTour removes a tour from the manifest, and any others with the same name.
func DeleteTour(dirPath string, name string) error {
	return editTours(dirPath, func(m *GraphDTO) (bool, error) {
		if _, err := findTour(m, name); err != nil {
			return false, err
		}
		m.Tours = slices.DeleteFunc(m.Tours, func(t TourDTO) bool { return t.Name == name })
		return true, nil
	})
}

// AddGuidesToTour adds the guides that a tour doesn't have yet to its end. If any guide doesn't exist or can't be read,
// it returns an error and saves nothing.
func AddGuidesToTour(dirPath string, name string, guideIDs []string) error {
	return editTours(dirPath, func(m *GraphDTO) (bool, error) {
		scan, err := scanGraphDir(dirPath)
		if err != nil {
			return false, err
		}
		for _, id := range guideIDs {
			if err := scan.requireGuide(id); err != nil {
				return false, err
			}
		}
		tour, err := findTour(m, name)
		if err != nil {
			return false, err
		}
		changed := false
		for _, id := range guideIDs {
			if !slices.Contains(tour.Guides, id) {
				tour.Guides = append(tour.Guides, id)
				changed = true
			}
		}
		return changed, nil
	})
}

// RemoveGuideFromTour removes a guide from a tour. The guide doesn't have to exist.
func RemoveGuideFromTour(dirPath string, name string, guideID string) error {
	return editTours(dirPath, func(m *GraphDTO) (bool, error) {
		tour, err := findTour(m, name)
		if err != nil {
			return false, err
		}
		if !slices.Contains(tour.Guides, guideID) {
			return false, fmt.Errorf("guide '%s' not found in tour '%s'", guideID, name)
		}
		tour.Guides = slices.DeleteFunc(tour.Guides, func(id string) bool { return id == guideID })
		return true, nil
	})
}

func findTour(m *GraphDTO, name string) (*TourDTO, error) {
	i := slices.IndexFunc(m.Tours, func(t TourDTO) bool { return t.Name == name })
	if i < 0 {
		return nil, fmt.Errorf("tour '%s' not found", name)
	}
	return &m.Tours[i], nil
}

// editTours locks the graph, lets change edit the tours of its manifest, and saves them if change reports true.
func editTours(dirPath string, change func(m *GraphDTO) (bool, error)) error {
	unlock, err := graphlock.Lock(dirPath)
	if err != nil {
		return err
	}
	defer unlock()

	manifest, content, err := readManifest(dirPath)
	if err != nil {
		return err
	}
	if changed, err := change(manifest); err != nil || !changed {
		return err
	}
	data, err := editManifest(content, manifest)
	if err != nil {
		return fmt.Errorf("failed to save %s: %w", manifest.ManifestFile, err)
	}
	if err := writeManifestFile(dirPath, manifest, data); err != nil {
		return fmt.Errorf("failed to save %s: %w", manifest.ManifestFile, err)
	}
	return nil
}
