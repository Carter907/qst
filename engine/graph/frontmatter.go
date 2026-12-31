package graph

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Carter907/qst/engine/internal/atomicfile"
	"github.com/Carter907/qst/engine/internal/graphlock"
	"gopkg.in/yaml.v3"
)

var utf8BOM = []byte("\uFEFF")

// GuideMetadata is the frontmatter of a guide, with its fields in the order that the qst commands write them.
type GuideMetadata struct {
	Prerequisites []string      `yaml:"prerequisites"`
	SubGuides     []SubGuideDTO `yaml:"sub_guides"`
	Scope         string        `yaml:"scope"`
	Tags          []string      `yaml:"tags"`
}

// FrontmatterState describes the frontmatter of a Markdown file.
type FrontmatterState int

const (
	// FrontmatterNone means that the first line isn't "---".
	FrontmatterNone FrontmatterState = iota
	// FrontmatterValid means that the first line is "---" and a later one closes it.
	FrontmatterValid
	// FrontmatterMalformed means that the first line is "---" and nothing closes it.
	FrontmatterMalformed
)

// DetectFrontmatter reports whether a Markdown file has frontmatter. It doesn't check that the YAML in it can be read.
func DetectFrontmatter(content []byte) FrontmatterState {
	state, _, _ := findFrontmatter(content)
	return state
}

// findFrontmatter returns where the lines between the two "---" lines start and end, if the file has both.
func findFrontmatter(content []byte) (state FrontmatterState, start int, end int) {
	if bytes.HasPrefix(content, utf8BOM) {
		start = len(utf8BOM)
	}
	first, _, _ := bytes.Cut(content[start:], []byte("\n"))
	if !isFrontmatterDelimiter(first) {
		return FrontmatterNone, 0, 0
	}
	start = min(start+len(first)+1, len(content))
	for end = start; end < len(content); {
		line, _, _ := bytes.Cut(content[end:], []byte("\n"))
		if isFrontmatterDelimiter(line) {
			return FrontmatterValid, start, end
		}
		end += len(line) + 1
	}
	return FrontmatterMalformed, 0, 0
}

func isFrontmatterDelimiter(line []byte) bool {
	return string(bytes.TrimSpace(line)) == "---"
}

// replaceFrontmatter returns a guide file with new metadata. Everything outside the two "---" lines keeps its bytes.
func replaceFrontmatter(content []byte, meta GuideMetadata) ([]byte, error) {
	state, start, end := findFrontmatter(content)
	if state != FrontmatterValid {
		return nil, fmt.Errorf("invalid or missing YAML frontmatter")
	}
	data, err := marshalFrontmatter(meta, lineEnding(content[:start]))
	if err != nil {
		return nil, err
	}
	return bytes.Join([][]byte{content[:start], data, content[end:]}, nil), nil
}

func marshalFrontmatter(meta GuideMetadata, newline string) ([]byte, error) {
	if meta.Prerequisites == nil {
		meta.Prerequisites = []string{}
	}
	if meta.SubGuides == nil {
		meta.SubGuides = []SubGuideDTO{}
	}
	if meta.Tags == nil {
		meta.Tags = []string{}
	}
	data, err := yaml.Marshal(&meta)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal frontmatter: %w", err)
	}
	return bytes.ReplaceAll(data, []byte("\n"), []byte(newline)), nil
}

func lineEnding(content []byte) string {
	if bytes.Contains(content, []byte("\r\n")) {
		return "\r\n"
	}
	return "\n"
}

// PrependFrontmatter adds frontmatter to a Markdown file in the graph at dirPath. It keeps the file's text, line endings
// and permissions. It returns an error if the file already has frontmatter, or starts with a "---" that nothing closes.
func PrependFrontmatter(dirPath string, path string, meta GuideMetadata) error {
	unlock, err := graphlock.Lock(dirPath)
	if err != nil {
		return err
	}
	defer unlock()

	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	switch DetectFrontmatter(content) {
	case FrontmatterValid:
		return fmt.Errorf("file already contains YAML frontmatter: %s", path)
	case FrontmatterMalformed:
		return fmt.Errorf("file starts with '---' but has no closing frontmatter delimiter: %s", path)
	}

	body := bytes.TrimPrefix(content, utf8BOM)
	newline := lineEnding(body)
	data, err := marshalFrontmatter(meta, newline)
	if err != nil {
		return err
	}

	var out bytes.Buffer
	out.WriteString("---" + newline)
	out.Write(data)
	out.WriteString("---" + newline)
	if len(bytes.TrimSpace(body)) > 0 {
		out.WriteString(newline)
		out.Write(body)
		if !bytes.HasSuffix(body, []byte("\n")) {
			out.WriteString(newline)
		}
	}
	return atomicfile.Write(path, out.Bytes())
}

// WalkMarkdownFiles returns the Markdown files under root, sorted, without hidden files and ignored folders. root can be
// any folder in a graph, so use IsGuidePath to leave out the files that aren't guides.
func WalkMarkdownFiles(root string) ([]string, error) {
	cleanRoot := filepath.Clean(root)
	var files []string
	err := WalkDir(cleanRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if path != cleanRoot && IsIgnoredDir(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) == ".md" && !strings.HasPrefix(info.Name(), ".") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}
