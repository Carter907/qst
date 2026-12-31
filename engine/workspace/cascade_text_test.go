package workspace

import (
	"path/filepath"
	"strings"
	"testing"
)

// Renaming and deleting a guide change only the frontmatter of the guides that refer to it, in the style that the qst
// commands write.
func TestRenameAndDeleteKeepTheTextOfOtherGuides(t *testing.T) {
	const before = "---\nprerequisites:\n    - Old\nsub_guides: []\nscope: definition\ntags: []\n---\n"
	renamed := strings.Replace(before, "Old", "New", 1)
	deleted := strings.Replace(before, "prerequisites:\n    - Old\n", "prerequisites: []\n", 1)
	crlf := func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }
	same := func(s string) string { return s }

	for name, tt := range map[string]struct {
		style func(string) string // how the frontmatter is written
		body  string
	}{
		"LF":                       {same, "\n# Body\n"},
		"CRLF":                     {crlf, "\r\n# Body\r\n"},
		"byte order mark":          {func(s string) string { return "\uFEFF" + s }, "# Body\n"},
		"LF with CRLF in the body": {same, "one\r\ntwo\n"},
		"no final newline":         {same, "# Body"},
		"blank lines at the end":   {same, "# Body \n\n\n"},
	} {
		t.Run(name, func(t *testing.T) {
			for action, want := range map[string]string{"rename": renamed, "delete": deleted} {
				dir := t.TempDir()
				writeFile(t, dir, "manifest.yaml", "format_version: 1\ntitle: Test\nscopes: [definition]\ntours: []\n")
				writeFile(t, dir, "Old.md", "---\nscope: definition\n---\n# Old\n")
				writeFile(t, dir, "Other.md", tt.style(before)+tt.body)

				var err error
				if action == "rename" {
					_, err = RenameGuide(dir, "Old", "New")
				} else {
					_, err = DeleteGuide(dir, "Old", DeleteGuideOptions{UnlinkReferences: true})
				}
				if err != nil {
					t.Fatalf("%s: %v", action, err)
				}
				if got, want := readFile(t, filepath.Join(dir, "Other.md")), tt.style(want)+tt.body; got != want {
					t.Errorf("%s wrote:\n%q\nwant:\n%q", action, got, want)
				}
			}
		})
	}
}
