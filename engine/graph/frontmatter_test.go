package graph

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// readGuideFile parses a file, and returns an error if its frontmatter is missing or can't be read.
func readGuideFile(path string) (*GuideDetailDTO, error) {
	guide, _, err := parseGuideFileTolerant(filepath.Dir(path), path)
	if err != nil {
		return nil, err
	}
	if guide.ParseError != "" {
		return nil, errors.New(guide.ParseError)
	}
	if !guide.HasFrontmatter {
		return nil, errors.New("missing frontmatter")
	}
	return guide, nil
}

func TestDetectFrontmatter(t *testing.T) {
	tests := []struct {
		name    string
		content []byte
		want    FrontmatterState
	}{
		{
			name:    "empty file",
			content: []byte(""),
			want:    FrontmatterNone,
		},
		{
			name:    "plain markdown",
			content: []byte("# Title\n\nSome body text.\n"),
			want:    FrontmatterNone,
		},
		{
			name:    "valid LF frontmatter",
			content: []byte("---\nscope: definition\n---\n\n# Body\n"),
			want:    FrontmatterValid,
		},
		{
			name:    "valid CRLF frontmatter",
			content: []byte("---\r\nscope: definition\r\n---\r\n\r\n# Body\r\n"),
			want:    FrontmatterValid,
		},
		{
			name:    "valid frontmatter with UTF-8 BOM",
			content: append([]byte{0xEF, 0xBB, 0xBF}, []byte("---\nscope: definition\n---\n# Body\n")...),
			want:    FrontmatterValid,
		},
		{
			name:    "plain markdown with UTF-8 BOM",
			content: append([]byte{0xEF, 0xBB, 0xBF}, []byte("# Body\n")...),
			want:    FrontmatterNone,
		},
		{
			name:    "leading blank line before delimiter",
			content: []byte("\n---\nscope: definition\n---\n"),
			want:    FrontmatterNone,
		},
		{
			name:    "two horizontal rules later in body",
			content: []byte("# Title\n\n---\n\nSection\n\n---\n\nFooter\n"),
			want:    FrontmatterNone,
		},
		{
			name:    "unclosed leading delimiter",
			content: []byte("---\nscope: definition\n# Forgot to close\n"),
			want:    FrontmatterMalformed,
		},
		{
			name:    "empty delimited block",
			content: []byte("---\n---\n# Body\n"),
			want:    FrontmatterValid,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := DetectFrontmatter(tc.content); got != tc.want {
				t.Errorf("DetectFrontmatter() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPrependFrontmatter(t *testing.T) {
	t.Run("plain file preserves body and permissions", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "Plain.md")
		body := "## Heading\n\nBody paragraph without trailing newline"
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatalf("write failed: %v", err)
		}

		err := PrependFrontmatter(dir, p, GuideMetadata{
			Scope: "definition",
			Tags:  []string{"core"},
		})
		if err != nil {
			t.Fatalf("PrependFrontmatter() unexpected error: %v", err)
		}

		info, err := os.Stat(p)
		if err != nil {
			t.Fatalf("stat failed: %v", err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("expected mode 0600 preserved, got %o", info.Mode().Perm())
		}

		g, err := readGuideFile(p)
		if err != nil {
			t.Fatalf("readGuideFile() failed on formatted file: %v", err)
		}
		if g.Scope != "definition" {
			t.Errorf("expected scope 'definition', got %q", g.Scope)
		}
		if len(g.Tags) != 1 || g.Tags[0] != "core" {
			t.Errorf("expected tags [core], got %v", g.Tags)
		}
		if !strings.Contains(g.Body, "Body paragraph without trailing newline") {
			t.Errorf("expected original body preserved, got %q", g.Body)
		}
	})

	t.Run("empty file writes clean frontmatter without extra blank lines", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "Empty.md")
		if err := os.WriteFile(p, []byte{}, 0o644); err != nil {
			t.Fatalf("write failed: %v", err)
		}

		if err := PrependFrontmatter(dir, p, GuideMetadata{Scope: "definition"}); err != nil {
			t.Fatalf("PrependFrontmatter() unexpected error: %v", err)
		}

		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read failed: %v", err)
		}
		if !strings.HasSuffix(string(data), "---\n") {
			t.Errorf("expected empty file to end cleanly with '---\\n', got %q", string(data))
		}
		if _, err := readGuideFile(p); err != nil {
			t.Fatalf("readGuideFile() failed on formatted empty file: %v", err)
		}
	})

	t.Run("strips leading UTF-8 BOM cleanly", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "BOM.md")
		raw := append([]byte{0xEF, 0xBB, 0xBF}, []byte("# BOM Title\n")...)
		if err := os.WriteFile(p, raw, 0o644); err != nil {
			t.Fatalf("write failed: %v", err)
		}

		if err := PrependFrontmatter(dir, p, GuideMetadata{Scope: "definition"}); err != nil {
			t.Fatalf("PrependFrontmatter() unexpected error: %v", err)
		}

		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read failed: %v", err)
		}
		if strings.HasPrefix(string(data), "\xEF\xBB\xBF") {
			t.Errorf("expected leading BOM to be stripped")
		}
		if strings.Contains(string(data), "\xEF\xBB\xBF") {
			t.Errorf("expected no BOM remaining in body")
		}
	})

	t.Run("preserves CRLF line endings when prepending frontmatter", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "Windows.md")
		raw := "# Windows Note\r\n\r\nBody line without trailing newline"
		if err := os.WriteFile(p, []byte(raw), 0o644); err != nil {
			t.Fatalf("write failed: %v", err)
		}

		if err := PrependFrontmatter(dir, p, GuideMetadata{Scope: "definition"}); err != nil {
			t.Fatalf("PrependFrontmatter() unexpected error: %v", err)
		}

		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read failed: %v", err)
		}
		text := string(data)
		if !strings.HasPrefix(text, "---\r\n") {
			t.Errorf("expected CRLF frontmatter delimiter, got %q", text)
		}
		if strings.Contains(strings.ReplaceAll(text, "\r\n", ""), "\n") {
			t.Errorf("expected no bare LF bytes in CRLF file, got %q", text)
		}
		if !strings.HasSuffix(text, "\r\n") {
			t.Errorf("expected trailing CRLF, got %q", text)
		}
		if _, err := readGuideFile(p); err != nil {
			t.Fatalf("readGuideFile() failed on CRLF formatted file: %v", err)
		}
	})

	t.Run("rejects file with existing frontmatter without modifying", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "Existing.md")
		orig := "---\nscope: definition\nprerequisites: []\nsub_guides: []\ntags: []\n---\n\n# Existing\n"
		if err := os.WriteFile(p, []byte(orig), 0o644); err != nil {
			t.Fatalf("write failed: %v", err)
		}

		err := PrependFrontmatter(dir, p, GuideMetadata{Scope: "definition"})
		if err == nil || !strings.Contains(err.Error(), "already contains YAML frontmatter") {
			t.Fatalf("expected duplicate frontmatter error, got: %v", err)
		}

		after, _ := os.ReadFile(p)
		if string(after) != orig {
			t.Errorf("expected file to remain unchanged on error")
		}
	})

	t.Run("rejects file with unclosed delimiter without modifying", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "Malformed.md")
		orig := "---\nscope: definition\n# Missing closing delimiter\n"
		if err := os.WriteFile(p, []byte(orig), 0o644); err != nil {
			t.Fatalf("write failed: %v", err)
		}

		err := PrependFrontmatter(dir, p, GuideMetadata{Scope: "definition"})
		if err == nil || !strings.Contains(err.Error(), "no closing frontmatter delimiter") {
			t.Fatalf("expected malformed frontmatter error, got: %v", err)
		}

		after, _ := os.ReadFile(p)
		if string(after) != orig {
			t.Errorf("expected file to remain unchanged on error")
		}
	})
}

func TestPrependFrontmatterOutput(t *testing.T) {
	const added = "---\nprerequisites: []\nsub_guides:\n    - guide: Child\n      segment: 1-2\nscope: definition\ntags:\n    - core\n---\n"
	meta := GuideMetadata{Scope: "definition", SubGuides: []SubGuideDTO{{Guide: "Child", Segment: "1-2"}}, Tags: []string{"core"}}
	for name, tt := range map[string]struct{ body, want string }{
		"text":             {"# Body\n\n---\n", added + "\n# Body\n\n---\n"},
		"no final newline": {"# Body", added + "\n# Body\n"},
		"blank":            {"\n \n", added},
		"CRLF":             {"# Body\r\nText", strings.ReplaceAll(added+"\n# Body\nText\n", "\n", "\r\n")},
		"byte order mark":  {"\uFEFF# Body\n", added + "\n# Body\n"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			p := filepath.Join(dir, "Guide.md")
			if err := os.WriteFile(p, []byte(tt.body), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := PrependFrontmatter(dir, p, meta); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestWalkMarkdownFiles(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"sub", ".materials", ".git", "public", "vendor", "assets"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatalf("mkdir %s failed: %v", sub, err)
		}
	}

	write := func(rel string) {
		if err := os.WriteFile(filepath.Join(dir, rel), []byte("# Note\n"), 0o644); err != nil {
			t.Fatalf("write %s failed: %v", rel, err)
		}
	}

	write("b.md")
	write("a.md")
	write("sub/nested.md")
	write("notes.txt")
	write(".hidden.md")
	write(".materials/sheet.md")
	write(".git/HEAD.md")
	write("public/out.md")
	write("vendor/lib.md")
	write("assets/readme.md")

	got, err := WalkMarkdownFiles(dir)
	if err != nil {
		t.Fatalf("WalkMarkdownFiles() unexpected error: %v", err)
	}

	want := []string{
		filepath.Join(dir, "a.md"),
		filepath.Join(dir, "b.md"),
		filepath.Join(dir, "sub", "nested.md"),
	}
	if len(got) != len(want) {
		t.Fatalf("WalkMarkdownFiles() got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("WalkMarkdownFiles()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

const walkTestGuide = "---\nscope: definition\n---\n# Guide\n"

// createLinkedGraph returns a symlink to a graph directory holding A.md and sub/B.md.
func createLinkedGraph(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	for name, content := range map[string]string{
		"manifest.yaml": "title: Linked\nscopes: [definition]\n",
		"A.md":          walkTestGuide,
		"sub/B.md":      walkTestGuide,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write failed: %v", err)
		}
	}

	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}
	return link
}

func TestWalkMarkdownFiles_SymlinkedRoot(t *testing.T) {
	link := createLinkedGraph(t)

	files, err := WalkMarkdownFiles(link)
	if err != nil {
		t.Fatalf("WalkMarkdownFiles() unexpected error: %v", err)
	}
	want := []string{filepath.Join(link, "A.md"), filepath.Join(link, "sub", "B.md")}
	if !slices.Equal(files, want) {
		t.Errorf("expected paths under the link %v, got %v", want, files)
	}
}

func TestWalkMarkdownFiles_DoesNotDescendIntoNestedDirSymlink(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink(createLinkedGraph(t), filepath.Join(dir, "nested")); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}

	files, err := WalkMarkdownFiles(dir)
	if err != nil {
		t.Fatalf("WalkMarkdownFiles() unexpected error: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("expected no files, got %v", files)
	}
}
