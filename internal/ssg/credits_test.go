package ssg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHomePageCredits(t *testing.T) {
	const link = `<a href="https://creativecommons.org/licenses/by/4.0/" rel="license noopener noreferrer">CC BY 4.0</a>`

	tests := []struct {
		name    string
		credits string
		want    string
	}{
		{"neither", "", ""},
		{"both", "authors: [Ada, Ben]\nlicense: CC-BY-4.0\n", "By Ada and Ben · " + link},
		{"one author", "authors: [Ada]\n", "By Ada"},
		{"three authors", "authors: [Ada, Ben, Cy]\n", "By Ada, Ben and Cy"},
		{"license only", "license: cc-by-4.0\n", link},
		{"other license", "authors: [Ada]\nlicense: All rights reserved\n", "By Ada · All rights reserved"},
		{"markup", "authors: [\"<b>Ada</b>\"]\nlicense: <script>\n", "By &lt;b&gt;Ada&lt;/b&gt; · &lt;script&gt;"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, out := t.TempDir(), t.TempDir()
			files := map[string]string{
				"manifest.yaml": "format: 2\n" + tt.credits + "title: Test\nscopes: [definition]\n",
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

			_, rest, found := strings.Cut(string(page), `<p class="home-credits">`)
			got, _, _ := strings.Cut(rest, "</p>")
			if found != (tt.want != "") || got != tt.want {
				t.Errorf("credits = %q, want %q", got, tt.want)
			}
		})
	}
}
