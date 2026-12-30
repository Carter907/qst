package ssg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHomePageSubjects(t *testing.T) {
	tests := []struct {
		name     string
		subjects string
		want     string // "" means no line
	}{
		{"none", "", ""},
		{"empty list", "subjects: []\n", ""},
		{"one", "subjects: [Mathematics]\n", "Subject: Mathematics"},
		{"manifest order", "subjects: [Science, Data and AI, Law]\n", "Subjects: Science, Data and AI, Law"},
		{"markup", "subjects: [<b>Law</b>]\n", "Subject: &lt;b&gt;Law&lt;/b&gt;"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, out := t.TempDir(), t.TempDir()
			files := map[string]string{
				"manifest.yaml": "format: 4\n" + tt.subjects + "title: Test\nscopes: [definition]\n",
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

			_, rest, found := strings.Cut(string(page), `<p class="home-subjects">`)
			got, _, _ := strings.Cut(rest, "</p>")
			if found != (tt.want != "") || got != tt.want {
				t.Errorf("subjects = %q, want %q", got, tt.want)
			}
		})
	}
}
