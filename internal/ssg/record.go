package ssg

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Carter907/qst/internal/graph"
)

// buildRecordName is a hidden file in the output folder that lists the pages and media the
// last build created there, so that the next build can remove the ones it no longer creates.
const buildRecordName = ".qst-build.json"

// buildRecord holds slash-separated paths relative to the output folder.
type buildRecord struct {
	Files []string `json:"files"`
}

// buildOutput tracks the pages and media that one build creates in the output folder.
type buildOutput struct {
	root  *os.Root // keeps every removal inside the output folder
	files []string
}

// startBuildOutput removes files that an earlier build created and this one won't. Files that
// no build recorded are left alone. Call it before writing pages: on a case-insensitive
// filesystem, removing a page after its guide was renamed from "limits" to "Limits" would
// delete the new page. The caller must call finish or close.
func startBuildOutput(outDir string, files []string, warn func(format string, args ...any)) (*buildOutput, error) {
	root, err := os.OpenRoot(outDir)
	if err != nil {
		return nil, err
	}
	out := &buildOutput{root: root, files: files}
	if err := out.removeStale(warn); err != nil {
		out.close()
		return nil, err
	}
	return out, nil
}

func (o *buildOutput) removeStale(warn func(format string, args ...any)) error {
	current := make(map[string]bool, len(o.files))
	for _, f := range o.files {
		current[f] = true
	}

	old, err := o.readRecord()
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) && warn != nil {
			warn("Warning: could not read %s, so pages of deleted guides may remain: %v\n", buildRecordName, err)
		}
		o.warnUnknownPages(current, warn)
	}

	// Until this build finishes, record both sets so that a failed build loses track of nothing.
	all := maps.Clone(current)
	for _, f := range old {
		all[f] = true
	}
	if err := o.writeRecord(slices.Collect(maps.Keys(all))); err != nil {
		return err
	}

	for _, f := range old {
		if current[f] {
			continue
		}
		name := filepath.FromSlash(f)
		if err := o.root.Remove(name); err != nil {
			// A file that is already gone needs no removal, however the removal failed.
			if _, statErr := os.Lstat(filepath.Join(o.root.Name(), name)); errors.Is(statErr, fs.ErrNotExist) {
				continue
			}
			return fmt.Errorf("failed to remove '%s', which is no longer in the graph: %w", f, err)
		}
		// Remove the folders this leaves empty. Remove fails on the first one that isn't.
		for dir := filepath.Dir(name); dir != "." && o.root.Remove(dir) == nil; {
			dir = filepath.Dir(dir)
		}
	}
	return nil
}

// warnUnknownPages lists HTML files that might be left over from a version of qst that kept no record.
func (o *buildOutput) warnUnknownPages(current map[string]bool, warn func(format string, args ...any)) {
	if warn == nil {
		return
	}
	var unknown []string
	_ = fs.WalkDir(o.root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p == "assets/vendor" || (p != "." && strings.HasPrefix(d.Name(), ".")) {
				return fs.SkipDir
			}
			return nil
		}
		if path.Ext(p) == ".html" && !current[p] {
			unknown = append(unknown, p)
		}
		return nil
	})
	if len(unknown) > 0 {
		warn("Warning: this build did not create these pages in the output folder. Delete any that belong to old guides:\n  %s\n", strings.Join(unknown, "\n  "))
	}
}

// finish records the files of a completed build.
func (o *buildOutput) finish() error {
	defer o.close()
	return o.writeRecord(o.files)
}

func (o *buildOutput) close() {
	_ = o.root.Close()
}

// readRecord returns the recorded files, without any that a build could not have created.
func (o *buildOutput) readRecord() ([]string, error) {
	data, err := o.root.ReadFile(buildRecordName)
	if err != nil {
		return nil, err
	}
	var record buildRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(record.Files, func(f string) bool {
		ext := path.Ext(f)
		return !filepath.IsLocal(filepath.FromSlash(f)) || (ext != ".html" && !graph.IsStaticAssetExt(ext))
	}), nil
}

func (o *buildOutput) writeRecord(files []string) error {
	data, err := json.MarshalIndent(buildRecord{Files: slices.Sorted(slices.Values(files))}, "", "  ")
	if err != nil {
		return err
	}
	if err := o.root.WriteFile(buildRecordName, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", buildRecordName, err)
	}
	return nil
}
