package ssg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHomePageSources(t *testing.T) {
	tests := []struct {
		name    string
		sources string
		want    []string // in order; nil means no section
	}{
		{"none", "", nil},
		{"empty list", "sources: []\n", nil},
		{"title only", "sources: [{title: Book}]\n", []string{`<div class="source-title">Book</div>`}},
		{
			"every field",
			"sources: [{title: Book, by: Ada and Ben, url: \"https://example.com/book\", note: Sets the order.}]\n",
			[]string{
				`<div class="source-title"><a href="https://example.com/book" rel="noopener noreferrer">Book</a></div>`,
				`<div class="source-detail">Ada and Ben</div>`,
				`<div class="source-detail">Sets the order.</div>`,
			},
		},
		{
			"manifest order",
			"sources: [{title: Zebra}, {title: Apple}]\n",
			[]string{`<div class="source-title">Zebra</div>`, `<div class="source-title">Apple</div>`},
		},
		{
			"markup",
			"sources: [{title: <b>Book</b>, note: <script>}]\n",
			[]string{`<div class="source-title">&lt;b&gt;Book&lt;/b&gt;</div>`, `<div class="source-detail">&lt;script&gt;</div>`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, out := t.TempDir(), t.TempDir()
			files := map[string]string{
				"manifest.yaml": "format: 3\n" + tt.sources + "title: Test\nscopes: [definition]\n",
				"Guide.md":      "---\nscope: definition\n---\n# Guide\n",
			}
			for name, content := range files {
				if err := os.WriteFile(filepath.Join(src, name), []byte(content), 0o644); err != nil {
					t.Fatalf("failed to write %s: %v", name, err)
				}
			}
			if err := BuildSiteWithOptions(BuildOptions{DirPath: src, OutDir: out, SkipVendor: true}); err != nil {
				t.Fatalf("build failed: %v", err)
			}
			page, err := os.ReadFile(filepath.Join(out, "index.html"))
			if err != nil {
				t.Fatalf("failed to read index.html: %v", err)
			}

			before, rest, found := strings.Cut(string(page), `<section class="sources-section">`)
			if found != (tt.want != nil) {
				t.Fatalf("section present = %v, want %v", found, tt.want != nil)
			}
			if found && !strings.Contains(before, `<table class="syllabus-table">`) {
				t.Error("expected the sources to come after the guides")
			}
			section, _, _ := strings.Cut(rest, "</section>")
			if got := strings.Count(section, "<div "); got != len(tt.want) {
				t.Errorf("section has %d lines, want %d:\n%s", got, len(tt.want), section)
			}
			for _, want := range tt.want {
				_, after, ok := strings.Cut(section, want)
				if !ok {
					t.Fatalf("expected %s next in:\n%s", want, section)
				}
				section = after
			}
		})
	}
}
