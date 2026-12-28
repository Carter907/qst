package graph

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	yaml "gopkg.in/yaml.v3"
)

// ParseError records a non-fatal error encountered while parsing a specific guide file
// (such as missing/invalid frontmatter, YAML syntax errors, or duplicate guide IDs).
type ParseError struct {
	ID   string
	Path string
	Err  error
}

func (e ParseError) Error() string {
	return e.Err.Error()
}

func (e ParseError) Unwrap() error {
	return e.Err
}

// ParseResult holds the valid guides and any per-file parse errors collected during a lenient graph walk.
type ParseResult struct {
	Guides map[string]Guide
	Errors []ParseError
}

// ErrorForID returns the first ParseError associated with the given guide ID, or nil if none exists.
func (r ParseResult) ErrorForID(id string) *ParseError {
	for i := range r.Errors {
		if r.Errors[i].ID == id {
			return &r.Errors[i]
		}
	}
	return nil
}

// CombinedError returns a single error joining all collected ParseErrors, or nil if there are none.
func (r ParseResult) CombinedError() error {
	if len(r.Errors) == 0 {
		return nil
	}
	errs := make([]error, len(r.Errors))
	for i, pe := range r.Errors {
		errs[i] = pe
	}
	return errors.Join(errs...)
}

type frontmatterParts struct {
	lines            []string
	frontmatter      string
	body             string
	newline          string
	frontMatterStart int
	frontMatterEnd   int
}

func extractFrontmatter(content []byte) (*frontmatterParts, error) {
	state, parts := scanFrontmatter(content)
	if state != FrontmatterValid || parts == nil || parts.frontMatterEnd <= 1 {
		return nil, fmt.Errorf("invalid or missing YAML frontmatter")
	}
	return parts, nil
}

// IsIgnoredDir returns true if a directory name should be skipped during graph traversal,
// archiving, static site generation, or file watching.
func IsIgnoredDir(name string) bool {
	return strings.HasPrefix(name, ".") || name == "public" || name == "node_modules" || name == "vendor" || name == "assets"
}

// IsGuidePath reports whether a file is a guide, given its path relative to the graph. docs/format.md
// defines the rule, and testdata/guide_files.json has a case for each part of it.
func IsGuidePath(relPath string) bool {
	parts := strings.Split(filepath.ToSlash(relPath), "/")
	folders, name := parts[:len(parts)-1], parts[len(parts)-1]
	if len(folders) > 0 && (folders[0] == "quizzes" || folders[0] == "curriculums") {
		return false
	}
	return !slices.ContainsFunc(folders, IsIgnoredDir) && !strings.HasPrefix(name, ".") && filepath.Ext(name) == ".md"
}

// guideFiles returns the path of every guide in a graph, sorted.
func guideFiles(dirPath string) ([]string, error) {
	files, err := WalkMarkdownFiles(dirPath)
	return slices.DeleteFunc(files, func(path string) bool {
		rel, err := filepath.Rel(dirPath, path)
		return err != nil || !IsGuidePath(rel)
	}), err
}

// CheckNewName returns an error if a graph already has a guide with this name, in any case. It includes guides
// that can't be parsed, but not the file at ownPath, which is the one getting the name.
func CheckNewName(dirPath, name, ownPath string) error {
	files, err := guideFiles(dirPath)
	if err != nil {
		return err
	}
	own, ownErr := os.Stat(ownPath)
	for _, path := range files {
		existing := strings.TrimSuffix(filepath.Base(path), ".md")
		if !strings.EqualFold(existing, name) {
			continue
		}
		if info, err := os.Stat(path); err == nil && ownErr == nil && os.SameFile(info, own) {
			continue
		}
		if existing == name {
			return fmt.Errorf("guide '%s' already exists in graph: %s", name, path)
		}
		return fmt.Errorf("guide '%s' already exists in graph, and names can't differ only by case: %s", existing, path)
	}
	return nil
}

// IsStaticAssetExt returns true if the file extension is a supported diagram or media asset.
func IsStaticAssetExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".png", ".jpg", ".jpeg", ".svg", ".gif", ".webp", ".mmd", ".mermaid":
		return true
	default:
		return false
	}
}

// normalizeMetadataSlices ensures nil slices in GuideMetadata serialize as empty YAML arrays [] rather than null.
func normalizeMetadataSlices(meta *GuideMetadata) {
	if meta.Prerequisites == nil {
		meta.Prerequisites = []string{}
	}
	if meta.SubGuides == nil {
		meta.SubGuides = []SubGuideRelation{}
	}
	if meta.Tags == nil {
		meta.Tags = []string{}
	}
}

// ParseGraphLenient reads all markdown files in the specified directory recursively,
// collecting per-file parse errors and duplicate guide ID conflicts into ParseResult.Errors
// instead of aborting on the first invalid file. Only filesystem errors and an unsupported
// manifest format are fatal.
func ParseGraphLenient(dirPath string) (ParseResult, error) {
	if err := checkGraphFormat(dirPath); err != nil {
		return ParseResult{}, err
	}

	files, err := guideFiles(dirPath)
	if err != nil {
		return ParseResult{}, err
	}

	guides := make(map[string]Guide)
	seenPaths := make(map[string]string)
	var parseErrs []ParseError

	for _, path := range files {
		baseName := filepath.Base(path)
		id := strings.TrimSuffix(baseName, filepath.Ext(baseName))

		guide, err := ParseGuide(path)
		if err != nil {
			parseErrs = append(parseErrs, ParseError{
				ID:   id,
				Path: path,
				Err:  fmt.Errorf("failed to parse %s: %w", path, err),
			})
			continue
		}

		if firstPath, seen := seenPaths[guide.ID]; seen {
			delete(guides, guide.ID)
			parseErrs = append(parseErrs, ParseError{
				ID:   guide.ID,
				Path: path,
				Err:  fmt.Errorf("duplicate guide ID '%s': found in %s and %s", guide.ID, firstPath, path),
			})
			continue
		}

		seenPaths[guide.ID] = path
		guides[guide.ID] = guide
	}

	return ParseResult{
		Guides: guides,
		Errors: parseErrs,
	}, nil
}

// ParseGraph reads all markdown files in the specified directory recursively,
// extracts their frontmatter, and returns a map of guide IDs to Guide structs.
// If any files fail to parse or have duplicate IDs, all collected errors are returned.
func ParseGraph(dirPath string) (map[string]Guide, error) {
	res, err := ParseGraphLenient(dirPath)
	if err != nil {
		return nil, err
	}
	if combinedErr := res.CombinedError(); combinedErr != nil {
		return nil, combinedErr
	}
	return res.Guides, nil
}

// ParseGuide reads a single markdown file, parses its frontmatter, and constructs a Guide struct.
func ParseGuide(path string) (Guide, error) {
	baseName := filepath.Base(path)
	id := strings.TrimSuffix(baseName, filepath.Ext(baseName))

	content, err := os.ReadFile(path)
	if err != nil {
		return Guide{}, err
	}

	parts, err := extractFrontmatter(content)
	if err != nil {
		return Guide{}, err
	}

	var meta GuideMetadata
	if err := yaml.Unmarshal([]byte(parts.frontmatter), &meta); err != nil {
		return Guide{}, fmt.Errorf("failed to parse yaml: %w", err)
	}

	hasContent := false
	for i := parts.frontMatterEnd + 1; i < len(parts.lines); i++ {
		if strings.TrimSpace(parts.lines[i]) != "" {
			hasContent = true
			break
		}
	}

	return Guide{
		ID:         id,
		Path:       path,
		Metadata:   meta,
		LineCount:  CountBodyLines(parts.body),
		HasContent: hasContent,
		Body:       parts.body,
	}, nil
}

// ParseGuidePermissive parses a markdown guide file, falling back to a plain body Guide
// if the file does not contain YAML frontmatter.
func ParseGuidePermissive(path string) (Guide, error) {
	if g, err := ParseGuide(path); err == nil {
		return g, nil
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return Guide{}, err
	}
	baseName := filepath.Base(path)
	id := strings.TrimSuffix(baseName, filepath.Ext(baseName))
	return Guide{
		ID:         id,
		Path:       path,
		Body:       string(src),
		HasContent: len(src) > 0,
	}, nil
}

// ParseConfig reads the manifest.yaml (or quest.yaml fallback) configuration file in the specified directory.
func ParseConfig(dirPath string) (Manifest, error) {
	content, err := readManifest(dirPath)
	if err != nil {
		return Manifest{}, err
	}
	if err := checkFormat(content); err != nil {
		return Manifest{}, err
	}

	var config Manifest
	if err := yaml.Unmarshal(content, &config); err != nil {
		return Manifest{}, fmt.Errorf("failed to parse manifest: %w", err)
	}

	return config, nil
}

// FindManifest returns the path of the manifest that dirPath uses: manifest.yaml, or quest.yaml
// if there isn't one. It reports false if dirPath has neither.
func FindManifest(dirPath string) (string, bool) {
	for _, name := range []string{"manifest.yaml", "quest.yaml"} {
		path := filepath.Join(dirPath, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, true
		}
	}
	return "", false
}

// readManifest returns the contents of the manifest that dirPath uses.
func readManifest(dirPath string) ([]byte, error) {
	path, ok := FindManifest(dirPath)
	if !ok {
		path = filepath.Join(dirPath, "manifest.yaml") // for the error message
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", filepath.Base(path), err)
	}
	return content, nil
}

// CreateManifest writes a new manifest.yaml to dirPath.
func CreateManifest(dirPath string, config Manifest) error {
	content, err := yaml.Marshal(&config)
	if err != nil {
		return fmt.Errorf("failed to marshal manifest.yaml: %w", err)
	}
	return os.WriteFile(filepath.Join(dirPath, "manifest.yaml"), content, 0o644)
}

// updateTours replaces the tours in the manifest that dirPath uses. It keeps the other fields as
// they are written, with their comments, but drops any that qst doesn't know.
func updateTours(dirPath string, tours []TourConfig) error {
	path, ok := FindManifest(dirPath)
	if !ok {
		return fmt.Errorf("no manifest found in %s", dirPath)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	updated, err := replaceTours(content, tours)
	if err != nil {
		return fmt.Errorf("failed to update %s: %w", filepath.Base(path), err)
	}
	return os.WriteFile(path, updated, 0o644)
}

func replaceTours(content []byte, tours []TourConfig) ([]byte, error) {
	var config Manifest
	if err := yaml.Unmarshal(content, &config); err != nil {
		return nil, err
	}
	config.Tours = tours
	plain, err := yaml.Marshal(&config)
	if err != nil {
		return nil, err
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(content, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return plain, nil
	}
	var newTours yaml.Node
	if err := newTours.Encode(tours); err != nil {
		return nil, err
	}

	root := doc.Content[0]
	var fields []*yaml.Node // alternating keys and values
	found := false
	for i := 0; i+1 < len(root.Content); i += 2 {
		key, value := root.Content[i], root.Content[i+1]
		if !manifestFields[key.Value] {
			continue
		}
		if key.Value == "tours" {
			value, found = &newTours, true
		}
		fields = append(fields, key, value)
	}
	if !found {
		fields = append(fields, &yaml.Node{Kind: yaml.ScalarNode, Value: "tours"}, &newTours)
	}
	root.Content = fields

	// Anchors and merge keys can tie a kept field to one that was dropped. If the result no
	// longer says the same thing, write the manifest without its comments instead.
	updated, err := yaml.Marshal(&doc)
	if err != nil {
		return plain, nil
	}
	var check Manifest
	if err := yaml.Unmarshal(updated, &check); err != nil {
		return plain, nil
	}
	if again, err := yaml.Marshal(&check); err != nil || !bytes.Equal(again, plain) {
		return plain, nil
	}
	return updated, nil
}

// manifestFields holds the YAML name of every Manifest field.
var manifestFields = func() map[string]bool {
	names := make(map[string]bool)
	for field := range reflect.TypeFor[Manifest]().Fields() {
		name, _, _ := strings.Cut(field.Tag.Get("yaml"), ",")
		names[name] = true
	}
	return names
}()

// UpdateGuideMetadata replaces the YAML frontmatter in the given file while preserving the rest of its content.
func UpdateGuideMetadata(path string, meta GuideMetadata) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	parts, err := extractFrontmatter(content)
	if err != nil {
		return fmt.Errorf("invalid or missing YAML frontmatter in %s", path)
	}

	normalizeMetadataSlices(&meta)

	metaBytes, err := yaml.Marshal(&meta)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	var newLines []string
	newLines = append(newLines, parts.lines[:parts.frontMatterStart+1]...)

	metaStr := strings.TrimRight(string(metaBytes), "\n")
	if metaStr != "" {
		newLines = append(newLines, strings.Split(metaStr, "\n")...)
	}

	newLines = append(newLines, parts.lines[parts.frontMatterEnd:]...)

	return os.WriteFile(path, []byte(strings.Join(newLines, parts.newline)), 0644)
}
