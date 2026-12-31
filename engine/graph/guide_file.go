package graph

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Carter907/qst/engine/internal/atomicfile"
	"github.com/Carter907/qst/engine/internal/graphlock"
)

// NewGuide returns a guide that isn't saved yet, so that ValidateSubGuideLink can check its links.
func NewGuide(id string, scope string, body string) GuideDetailDTO {
	body = strings.TrimSuffix(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	return GuideDetailDTO{ID: id, Scope: scope, Body: body, LineCount: countBodyLines(body)}
}

// CreateGuideFile writes a new guide in the style of the qst commands, and creates its folder. path has to end in ".md".
// It returns an error if the file exists, or CheckNewGuideName refuses its name. It checks nothing else about the guide.
func CreateGuideFile(dirPath string, path string, meta GuideMetadata, body string) error {
	unlock, err := graphlock.Lock(dirPath)
	if err != nil {
		return err
	}
	defer unlock()

	if _, err := os.Stat(path); err == nil {
		return errors.New("the file already exists")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := CheckNewGuideName(dirPath, strings.TrimSuffix(filepath.Base(path), ".md"), path); err != nil {
		return err
	}
	data, err := marshalFrontmatter(meta, "\n")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("failed to create guide folder: %w", err)
	}
	return atomicfile.Write(path, []byte("---\n"+string(data)+"---\n\n"+body))
}

// CheckNewGuideName returns an error if a graph already has a guide with this name, in any case. It includes guides that
// can't be read, but not the file at ownPath, which is the one getting the name.
func CheckNewGuideName(dirPath string, id string, ownPath string) error {
	paths, err := guidePaths(filepath.Clean(dirPath))
	if err != nil {
		return err
	}
	own, ownErr := os.Stat(ownPath)
	for _, path := range paths {
		existing := strings.TrimSuffix(filepath.Base(path), ".md")
		if !strings.EqualFold(existing, id) {
			continue
		}
		if info, err := os.Stat(path); err == nil && ownErr == nil && os.SameFile(info, own) {
			continue
		}
		if existing == id {
			return fmt.Errorf("guide '%s' already exists in graph: %s", id, path)
		}
		return fmt.Errorf("guide '%s' already exists in graph, and names can't differ only by case: %s", existing, path)
	}
	return nil
}
