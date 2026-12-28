package graph

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	yaml "gopkg.in/yaml.v3"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// FrontmatterState describes the YAML frontmatter status of a Markdown file.
type FrontmatterState int

const (
	// FrontmatterNone indicates the file does not start with a leading '---' delimiter on line 1.
	FrontmatterNone FrontmatterState = iota
	// FrontmatterValid indicates the file starts with '---' on line 1 and has a closing '---' delimiter.
	FrontmatterValid
	// FrontmatterMalformed indicates the file starts with '---' on line 1 but has no closing '---' delimiter.
	FrontmatterMalformed
)

// scanFrontmatter inspects raw Markdown bytes for a line-1 '---' frontmatter block,
// stripping an optional UTF-8 BOM and handling both LF and CRLF line endings.
func scanFrontmatter(content []byte) (FrontmatterState, *frontmatterParts) {
	raw := bytes.TrimPrefix(content, utf8BOM)
	if len(raw) == 0 {
		return FrontmatterNone, nil
	}

	newline := "\n"
	if bytes.Contains(raw, []byte("\r\n")) {
		newline = "\r\n"
	}

	contentStr := strings.ReplaceAll(string(raw), "\r\n", "\n")
	lines := strings.Split(contentStr, "\n")

	if strings.TrimSpace(lines[0]) != "---" {
		return FrontmatterNone, nil
	}

	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			frontmatterLines := lines[1:i]
			body := ""
			if i+1 < len(lines) {
				body = strings.Join(lines[i+1:], "\n")
			}
			return FrontmatterValid, &frontmatterParts{
				lines:            lines,
				frontmatter:      strings.Join(frontmatterLines, "\n"),
				body:             body,
				newline:          newline,
				frontMatterStart: 0,
				frontMatterEnd:   i,
			}
		}
	}

	return FrontmatterMalformed, nil
}

// DetectFrontmatter reports whether the given Markdown bytes contain no frontmatter,
// a delimited frontmatter block, or a malformed (unclosed) leading frontmatter delimiter.
func DetectFrontmatter(content []byte) FrontmatterState {
	state, _ := scanFrontmatter(content)
	return state
}

// PrependFrontmatterInPlace atomically prepends YAML frontmatter to an unformatted Markdown file,
// preserving its original body content and file permissions. It returns an error if the file
// already has frontmatter or has an unclosed leading '---' delimiter.
func PrependFrontmatterInPlace(path string, meta GuideMetadata) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	mode := info.Mode().Perm()
	if mode == 0 {
		mode = 0o644
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	switch DetectFrontmatter(raw) {
	case FrontmatterValid:
		return fmt.Errorf("file already contains YAML frontmatter: %s", path)
	case FrontmatterMalformed:
		return fmt.Errorf("file starts with '---' but has no closing frontmatter delimiter: %s", path)
	}

	bodyBytes := bytes.TrimPrefix(raw, utf8BOM)

	newline := "\n"
	if bytes.Contains(bodyBytes, []byte("\r\n")) {
		newline = "\r\n"
	}

	normalizeMetadataSlices(&meta)
	metaBytes, err := yaml.Marshal(&meta)
	if err != nil {
		return fmt.Errorf("failed to marshal frontmatter: %w", err)
	}
	if newline == "\r\n" {
		metaBytes = bytes.ReplaceAll(metaBytes, []byte("\n"), []byte("\r\n"))
	}

	var buf bytes.Buffer
	buf.WriteString("---" + newline)
	buf.Write(metaBytes)
	buf.WriteString("---" + newline)
	if len(bytes.TrimSpace(bodyBytes)) > 0 {
		buf.WriteString(newline)
		buf.Write(bodyBytes)
		if !bytes.HasSuffix(bodyBytes, []byte("\n")) {
			buf.WriteString(newline)
		}
	}

	tmpFile, err := os.CreateTemp(filepath.Dir(path), ".qst-fmt-*")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(buf.Bytes()); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Chmod(mode); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// WalkMarkdownFiles recursively collects all non-hidden .md files under root,
// skipping directories matched by IsIgnoredDir, and returns them sorted. root can be any folder in a
// graph, so use IsGuidePath to leave out the files that aren't guides.
func WalkMarkdownFiles(root string) ([]string, error) {
	cleanDir := filepath.Clean(root)
	if _, err := os.Stat(cleanDir); err != nil {
		return nil, err
	}

	var files []string
	err := WalkDir(cleanDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if info.IsDir() {
			if path == cleanDir {
				return nil
			}
			if IsIgnoredDir(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		if filepath.Ext(path) != ".md" {
			return nil
		}

		if strings.HasPrefix(info.Name(), ".") {
			return nil
		}

		files = append(files, path)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Strings(files)
	return files, nil
}
