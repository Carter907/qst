package graph

import (
	"os"
	"path/filepath"
)

// WalkDir is filepath.Walk for a graph directory that may itself be a symlink.
// filepath.Walk does not descend into a symlinked root, so the root is resolved first.
// Paths passed to fn stay under root as given. Symlinks below the root behave as in filepath.Walk.
func WalkDir(root string, fn filepath.WalkFunc) error {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		// Let filepath.Walk report the unreadable root to fn.
		return filepath.Walk(root, fn)
	}

	return filepath.Walk(realRoot, func(path string, info os.FileInfo, walkErr error) error {
		rel, err := filepath.Rel(realRoot, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return fn(root, info, walkErr)
		}
		return fn(filepath.Join(root, rel), info, walkErr)
	})
}
