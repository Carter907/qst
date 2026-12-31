package workspace

import (
	"encoding/json"
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/Carter907/qst/engine/graph"
)

func TestDeleteGuideWithNewErrors(t *testing.T) {
	const manifest = "title: T\nscopes: [definition, description]\nrequire_subguides: %R\nstrict_coverage: %S\ntours: []\n"
	const child = "---\nscope: definition\nprerequisites: []\nsub_guides: []\ntags: []\n---\n# Child\n"
	parent := func(subGuides, body string) string {
		return "---\nscope: description\nprerequisites: []\nsub_guides:\n" + subGuides + "tags: []\n---\n" + body
	}
	tests := []struct {
		code, require, strict, parent string
	}{
		{"missing_required_subguides", "true", "false", parent("  - {guide: Child, segment: \"1\"}\n", "# Parent\n")},
		{"strict_coverage_uncovered", "false", "true", parent("  - {guide: Child, segment: \"1\"}\n  - {guide: Other, segment: \"2\"}\n", "# Parent\nMore\n")},
		{"guide_unreferenced_marker", "false", "false", parent("  - {guide: Child, segment: \"@part\"}\n", "# Parent\n<!-- @part -->\nText\n<!-- /@part -->\n")},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "manifest.yaml", strings.NewReplacer("%R", tt.require, "%S", tt.strict).Replace(manifest))
			writeFile(t, dir, "Child.md", child)
			writeFile(t, dir, "Other.md", child)
			writeFile(t, dir, "Parent.md", tt.parent)
			if val, err := graph.Validate(dir); err != nil || !val.Valid {
				t.Fatalf("the graph should start valid: %+v, err = %v", val, err)
			}
			before := readFiles(t, dir)

			preview, err := PreviewDeleteReferences(dir, "Child")
			if err != nil || preview.CanProceed || len(preview.BlockingErrors) != 1 || preview.BlockingErrors[0].Code != tt.code {
				t.Fatalf("preview = %+v, err = %v", preview, err)
			}

			opts := DeleteGuideOptions{UnlinkReferences: true}
			if res, err := DeleteGuide(dir, "Child", opts); err != nil || res.Saved {
				t.Fatalf("without AllowNewErrors: res = %+v, err = %v", res, err)
			}
			if !maps.Equal(readFiles(t, dir), before) {
				t.Error("a refused delete changed files")
			}

			opts.AllowNewErrors = true
			res, err := DeleteGuide(dir, "Child", opts)
			if err != nil || !res.Saved || res.Validation.Valid {
				t.Fatalf("with AllowNewErrors: res = %+v, err = %v", res, err)
			}
			after := readFiles(t, dir)
			if _, exists := after["Child.md"]; exists || strings.Contains(after["Parent.md"], "Child") {
				t.Errorf("the guide or its reference is still there: %v", after)
			}
			val, err := graph.Validate(dir)
			if err != nil || val.ErrorCount != 1 || val.Issues[0].Code != tt.code {
				t.Errorf("validation = %+v, err = %v", val, err)
			}
		})
	}
}

func TestAllowNewErrorsIsNotReadFromJSON(t *testing.T) {
	var opts DeleteGuideOptions
	data := `{"unlink_references": true, "allow_new_errors": true, "AllowNewErrors": true, "-": true}`
	if err := json.Unmarshal([]byte(data), &opts); err != nil {
		t.Fatal(err)
	}
	if opts.AllowNewErrors || !opts.UnlinkReferences {
		t.Errorf("opts = %+v", opts)
	}
}

func TestPreviewDeleteReferencesSkipsPersonalFiles(t *testing.T) {
	dir := setupCascadeWorkspace(t)
	writeFile(t, dir, "quizzes/beta.yaml", deleteQuizYAML)
	writeFile(t, dir, ".notes.json", `{"notes": {"n": {"id": "n", "guide_id": "def_b", "text": "Mine"}}}`)

	want, err := PreviewDeleteGuide(dir, "def_b", true)
	if err != nil || want.NoteCount != 1 || want.PracticeRecordCount != 1 || want.QuizItemCount != 1 {
		t.Fatalf("full preview = %+v, err = %v", want, err)
	}
	want.NoteCount, want.PracticeRecordCount = 0, 0

	for _, damaged := range []string{"", ".notes.json", ".practice_history.json"} {
		if damaged != "" {
			writeFile(t, dir, damaged, "{")
			if _, err := PreviewDeleteGuide(dir, "def_b", true); err == nil {
				t.Errorf("the full preview should fail beside a damaged %s", damaged)
			}
		}
		got, err := PreviewDeleteReferences(dir, "def_b")
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("damaged %q: got %+v, err = %v, want %+v", damaged, got, err, want)
		}
	}
}
