package ssg

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func linkTo(t *testing.T, dir string) string {
	t.Helper()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}
	return link
}

func TestBuildSite_SymlinkedRoot(t *testing.T) {
	outDir := t.TempDir()
	err := BuildSiteWithOptions(BuildOptions{
		DirPath:    linkTo(t, createTestGraphDir(t)),
		OutDir:     outDir,
		SkipVendor: true,
	})
	if err != nil {
		t.Fatalf("BuildSiteWithOptions failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "Intro.html")); err != nil {
		t.Errorf("expected Intro.html: %v", err)
	}
}

func TestDevServer_WatchesSymlinkedRoot(t *testing.T) {
	dir := createTestGraphDir(t)
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}

	srv, err := NewDevServer(ServeOptions{
		TargetPath: linkTo(t, dir),
		Host:       "127.0.0.1",
		Offline:    true,
	})
	if err != nil {
		t.Fatalf("NewDevServer failed: %v", err)
	}
	defer srv.cleanupTempDirs()
	defer func() { _ = srv.listener.Close() }()
	defer func() { _ = srv.watcher.Close() }()

	realSub, err := filepath.EvalSymlinks(sub)
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if watched := srv.watcher.WatchList(); !slices.Contains(watched, realSub) {
		t.Errorf("expected %s to be watched, got %v", realSub, watched)
	}
}
