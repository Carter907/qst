package graph

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	yaml "gopkg.in/yaml.v3"
)

// studyFile is a file of practice questions, a quiz or a curriculum. docs/format.md defines where
// these name guides. Quest defines everything else in them.
type studyFile struct {
	rel     string // slash-separated path in the graph
	path    string
	content []byte
	doc     yaml.Node
}

// loadStudyFiles reads every study file in the graph, and fails if any of them can't be parsed.
func loadStudyFiles(dirPath string) ([]studyFile, error) {
	var files []studyFile
	load := func(path string) error {
		rel, err := filepath.Rel(dirPath, path)
		if err != nil {
			return err
		}
		f := studyFile{rel: filepath.ToSlash(rel), path: path}
		if f.content, err = os.ReadFile(path); err != nil {
			return err
		}
		if err := yaml.Unmarshal(f.content, &f.doc); err != nil {
			return fmt.Errorf("failed to parse %s: %w", f.rel, err)
		}
		files = append(files, f)
		return nil
	}

	if err := load(filepath.Join(dirPath, "items.yaml")); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, name := range []string{"quizzes", "curriculums"} {
		root := filepath.Join(dirPath, name)
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			continue
		}
		err := WalkDir(root, func(path string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			hidden := strings.HasPrefix(info.Name(), ".")
			if info.IsDir() {
				if hidden {
					return filepath.SkipDir
				}
				return nil
			}
			rel, err := filepath.Rel(dirPath, path)
			if err != nil || hidden || !isStudyFile(rel) {
				return err
			}
			return load(path)
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

// guideNames returns the nodes that name a guide, in the places docs/format.md lists.
func (f *studyFile) guideNames() []*yaml.Node {
	if len(f.doc.Content) == 0 {
		return nil
	}
	root := f.doc.Content[0]
	var names []*yaml.Node
	add := func(n *yaml.Node) {
		if n != nil && n.Kind == yaml.ScalarNode {
			names = append(names, n)
		}
	}

	if strings.HasPrefix(f.rel, "curriculums/") {
		for _, unit := range yamlItems(yamlField(root, "units")) {
			for _, guide := range yamlItems(yamlField(unit, "guides")) {
				add(curriculumGuide(guide))
			}
		}
		return names
	}
	for _, guide := range yamlItems(yamlField(root, "related_guides")) {
		add(guide)
	}
	for _, item := range yamlItems(yamlField(root, "items")) {
		add(yamlField(item, "guide_id"))
	}
	return names
}

// curriculumGuide returns the node that names a guide in a curriculum unit's list, whose entries are
// names or mappings with an id.
func curriculumGuide(entry *yaml.Node) *yaml.Node {
	if entry.Kind == yaml.MappingNode {
		return yamlField(entry, "id")
	}
	return entry
}

// yamlField returns the value of a mapping's key, or nil if there isn't one.
func yamlField(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

func yamlItems(n *yaml.Node) []*yaml.Node {
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	return n.Content
}

// studyChange is new content for a study file, ready to be written.
type studyChange struct {
	path    string
	content []byte
}

func writeStudyChanges(changes []studyChange) error {
	for _, c := range changes {
		if err := os.WriteFile(c.path, c.content, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// planStudyRename works out how to rename a guide in every study file, without writing anything.
// It also returns the number of names to change.
func planStudyRename(dirPath, oldID, newID string) ([]studyChange, int, error) {
	files, err := loadStudyFiles(dirPath)
	if err != nil {
		return nil, 0, err
	}
	var changes []studyChange
	total := 0
	for i := range files {
		f := &files[i]
		renames := make(map[*yaml.Node]string)
		for _, n := range f.guideNames() {
			if strings.TrimSpace(n.Value) == oldID {
				renames[n] = newID
			}
		}
		if len(renames) == 0 {
			continue
		}
		total += len(renames)
		content, err := f.replaceValues(renames)
		if err != nil {
			return nil, 0, err
		}
		changes = append(changes, studyChange{f.path, content})
	}
	return changes, total, nil
}

// replaceValues returns the file's content with the given scalars changed, and every other byte
// left as it is.
func (f *studyFile) replaceValues(values map[*yaml.Node]string) ([]byte, error) {
	nodes := make([]*yaml.Node, 0, len(values))
	for n := range values {
		nodes = append(nodes, n)
	}
	// Go backwards, so that a change doesn't move the ones still to come.
	slices.SortFunc(nodes, func(a, b *yaml.Node) int {
		if a.Line != b.Line {
			return b.Line - a.Line
		}
		return b.Column - a.Column
	})

	lines := bytes.SplitAfter(f.content, []byte("\n"))
	for _, n := range nodes {
		line := []rune(string(lines[n.Line-1]))
		before, rest := string(line[:n.Column-1]), string(line[n.Column-1:])
		length, ok := scalarLength(rest, n)
		if !ok {
			return nil, fmt.Errorf("can't change '%s' on line %d of %s, so change it by hand first", n.Value, n.Line, f.rel)
		}
		lines[n.Line-1] = []byte(before + formatScalar(values[n], n.Style) + rest[length:])
	}
	updated := bytes.Join(lines, nil)

	for n, value := range values {
		n.Value, n.Tag = value, "!!str"
	}
	return f.checked(updated)
}

// checked returns updated if it holds exactly the data in f.doc, which the caller has changed to
// match, and an error if editing the text changed anything else.
func (f *studyFile) checked(updated []byte) ([]byte, error) {
	var check yaml.Node
	if err := yaml.Unmarshal(updated, &check); err != nil || !sameYAML(&f.doc, &check) {
		return nil, fmt.Errorf("can't update %s without changing something else in it", f.rel)
	}
	return updated, nil
}

// scalarLength returns the length in bytes of the scalar n as written at the start of text. It
// reports false for forms it doesn't handle, such as text that spans lines.
func scalarLength(text string, n *yaml.Node) (int, bool) {
	switch n.Style {
	case 0:
		return len(n.Value), strings.HasPrefix(text, n.Value)
	case yaml.SingleQuotedStyle:
		raw := "'" + strings.ReplaceAll(n.Value, "'", "''") + "'"
		return len(raw), strings.HasPrefix(text, raw)
	case yaml.DoubleQuotedStyle:
		if !strings.HasPrefix(text, `"`) {
			return 0, false
		}
		for i := 1; i < len(text); i++ {
			switch text[i] {
			case '\\':
				i++
			case '"':
				return i + 1, true
			}
		}
	}
	return 0, false
}

// formatScalar writes a value in the given style, adding quotes to a plain one if it needs them.
func formatScalar(value string, style yaml.Style) string {
	if style == yaml.DoubleQuotedStyle {
		var b strings.Builder
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(value) // a string always encodes
		return strings.TrimSpace(b.String())
	}
	plain, err := yaml.Marshal(value)
	if style == 0 && err == nil && string(plain) == value+"\n" && !strings.ContainsAny(value, ",[]{}") {
		return value
	}
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

// sameYAML reports whether two documents hold the same data, however they are written.
func sameYAML(a, b *yaml.Node) bool {
	return a.Kind == b.Kind && a.Value == b.Value && a.ShortTag() == b.ShortTag() &&
		slices.EqualFunc(a.Content, b.Content, sameYAML)
}
