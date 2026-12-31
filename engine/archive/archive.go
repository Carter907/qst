// Package archive packs a graph into a .kng file, which is a zip archive, and unpacks it again.
package archive

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Carter907/qst/engine/graph"
)

// Pack writes a graph's manifest, guides, study files, images and diagrams to a .kng file. It doesn't check the graph.
// It returns the files it left out, apart from hidden files, build output, node_modules and other archives.
func Pack(dirPath string, outputPath string) (leftOut []string, err error) {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return nil, err
	}
	out, err := os.Create(outputPath)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	outInfo, err := out.Stat()
	if err != nil {
		return nil, err
	}

	// Closing the writer adds the list of files, without which the archive can't be opened.
	w := zip.NewWriter(out)
	defer func() { err = errors.Join(err, w.Close()) }()

	root := filepath.Clean(dirPath)
	err = graph.WalkDir(root, func(filePath string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, filePath)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		rel = filepath.ToSlash(rel)

		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") || info.Name() == "public" || info.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}

		// The archive itself may be inside the graph.
		if os.SameFile(info, outInfo) {
			return nil
		}
		if strings.HasPrefix(info.Name(), ".") || strings.EqualFold(path.Ext(rel), ".kng") {
			return nil
		}
		if !belongs(rel) {
			leftOut = append(leftOut, rel)
			return nil
		}
		return packFile(w, filePath, rel, info)
	})
	return leftOut, err
}

// belongs reports whether a file goes in an archive, given its slash-separated path in the graph.
func belongs(rel string) bool {
	folders := strings.Split(rel, "/")
	name := folders[len(folders)-1]
	if slices.ContainsFunc(folders[:len(folders)-1], graph.IsIgnoredDir) {
		return false
	}
	switch name {
	case "manifest.yaml", "manifest.yml", "quest.yaml", "quest.yml":
		return true
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".svg", ".gif", ".webp", ".mmd", ".mermaid":
		return true
	}
	return graph.IsGuidePath(rel) || isStudyFile(rel)
}

// isStudyFile reports whether a file holds practice questions, a quiz or a curriculum.
func isStudyFile(rel string) bool {
	if rel == "items.yaml" {
		return true
	}
	if !strings.HasPrefix(rel, "quizzes/") && !strings.HasPrefix(rel, "curriculums/") {
		return false
	}
	ext := strings.ToLower(path.Ext(rel))
	return ext == ".yaml" || ext == ".yml"
}

func packFile(w *zip.Writer, filePath string, rel string, info os.FileInfo) error {
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = rel // with forward slashes, so that it unpacks on every system
	header.Method = zip.Deflate
	dst, err := w.CreateHeader(header)
	if err != nil {
		return err
	}
	src, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	_, err = io.Copy(dst, src)
	return err
}

// Unpack writes every file in a .kng file to destDir. It doesn't check the graph. It stops at a file that would end up
// outside destDir.
func Unpack(inputPath string, destDir string) error {
	r, err := zip.OpenReader(inputPath)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()

	for _, f := range r.File {
		if err := unpackFile(f, destDir); err != nil {
			return err
		}
	}
	return nil
}

func unpackFile(f *zip.File, destDir string) (err error) {
	outPath := filepath.Join(destDir, f.Name)
	rel, err := filepath.Rel(destDir, outPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("illegal file path: %s", f.Name)
	}

	if f.FileInfo().IsDir() {
		return os.MkdirAll(outPath, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}

	src, err := f.Open()
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	// A symbolic link in the archive becomes a normal file, so no later file can follow it out of destDir.
	dst, err := os.OpenFile(outPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, f.Mode())
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, dst.Close()) }()
	_, err = io.Copy(dst, src)
	return err
}
