package graph

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Carter907/qst/engine/internal/graphlock"
)

const editManifestText = "title: Test\nscopes: [definition, description, explanation]\ntours: []\n"

// writeGraph writes a graph with these files. Its manifest is editManifestText unless files has another one.
func writeGraph(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	all := map[string]string{"manifest.yaml": editManifestText}
	if _, ok := files["quest.yaml"]; ok {
		delete(all, "manifest.yaml")
	}
	maps.Copy(all, files)
	for name, content := range all {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// readGraph returns the contents of every file in a graph, by relative path.
func readGraph(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// refuses checks that an edit fails with this message and changes nothing.
func refuses(t *testing.T, dir string, want string, edit func() error) {
	t.Helper()
	before := readGraph(t, dir)
	if err := edit(); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("expected an error containing %q, got %v", want, err)
	}
	if after := readGraph(t, dir); !maps.Equal(before, after) {
		t.Errorf("the files changed:\n%q\nwant:\n%q", after, before)
	}
}

func guideText(scope string, body string) string {
	return "---\nscope: " + scope + "\n---\n" + body
}

func mustReadGuide(t *testing.T, dir string, name string) *GuideDetailDTO {
	t.Helper()
	guide, err := readGuideFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return guide
}

func linkGraph(t *testing.T) string {
	t.Helper()
	return writeGraph(t, map[string]string{
		"Parent.md":      guideText("description", "one\ntwo\nthree\n"),
		"Other.md":       guideText("description", "text\n"),
		"Third.md":       guideText("description", "text\n"),
		"sub/Child.md":   guideText("definition", "text\n"),
		"Sibling.md":     guideText("definition", "text\n"),
		"Explanation.md": guideText("explanation", "text\n"),
	})
}

func TestRelationshipMutations(t *testing.T) {
	dir := linkGraph(t)

	if _, err := LinkGuides(dir, "Parent", []string{"Other", "Third"}, nil); err != nil {
		t.Fatal(err)
	}
	if got := mustReadGuide(t, dir, "Parent.md").Prerequisites; !slices.Equal(got, []string{"Other", "Third"}) {
		t.Errorf("prerequisites = %v", got)
	}
	refuses(t, dir, "prerequisite 'Other' is already linked to 'Parent'", func() error {
		_, err := LinkGuides(dir, "Parent", []string{"Other"}, nil)
		return err
	})
	if err := UnlinkGuides(dir, "Parent", []string{"Other"}, nil); err != nil {
		t.Fatal(err)
	}
	if got := mustReadGuide(t, dir, "Parent.md").Prerequisites; !slices.Equal(got, []string{"Third"}) {
		t.Errorf("prerequisites = %v", got)
	}

	// Each step links these sub-guides and expects the links that it returns, and the ones in the file.
	for _, step := range []struct{ links, returned, saved []SubGuideDTO }{
		{
			links:    []SubGuideDTO{{"Child", "1-2"}, {"Sibling", ""}},
			returned: []SubGuideDTO{{"Child", "1-2"}, {"Sibling", ""}},
			saved:    []SubGuideDTO{{"Child", "1-2"}, {"Sibling", ""}},
		},
		{ // replaced in place
			links:    []SubGuideDTO{{"Child", "2-3"}},
			returned: []SubGuideDTO{{"Child", "2-3"}},
			saved:    []SubGuideDTO{{"Child", "2-3"}, {"Sibling", ""}},
		},
		{ // kept
			links:    []SubGuideDTO{{"Child", ""}},
			returned: []SubGuideDTO{{"Child", "2-3"}},
			saved:    []SubGuideDTO{{"Child", "2-3"}, {"Sibling", ""}},
		},
	} {
		got, err := LinkGuides(dir, "Parent", nil, step.links)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, step.returned) {
			t.Errorf("linking %v returned %v, want %v", step.links, got, step.returned)
		}
		if saved := mustReadGuide(t, dir, "Parent.md").SubGuides; !slices.Equal(saved, step.saved) {
			t.Errorf("linking %v saved %v, want %v", step.links, saved, step.saved)
		}
	}
	if err := UnlinkGuides(dir, "Parent", []string{"Third"}, []string{"Child", "Sibling"}); err != nil {
		t.Fatal(err)
	}
	if got := mustReadGuide(t, dir, "Parent.md"); len(got.SubGuides)+len(got.Prerequisites) != 0 {
		t.Errorf("expected no links, got %v and %v", got.Prerequisites, got.SubGuides)
	}
}

func TestTagEdits(t *testing.T) {
	dir := writeGraph(t, map[string]string{"Guide.md": "---\nscope: definition\ntags: [a, b, a]\n---\n"})

	before := readGraph(t, dir)
	if err := AddTags(dir, "Guide", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if err := RemoveTags(dir, "Guide", nil); err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(before, readGraph(t, dir)) {
		t.Error("adding a tag that the guide has, or removing none, changed the file")
	}
	if err := AddTags(dir, "Guide", []string{"c", "b", "c", "d"}); err != nil {
		t.Fatal(err)
	}
	if got := mustReadGuide(t, dir, "Guide.md").Tags; !slices.Equal(got, []string{"a", "b", "a", "c", "d"}) {
		t.Errorf("tags = %v", got)
	}
	if err := RemoveTags(dir, "Guide", []string{"a", "d"}); err != nil {
		t.Fatal(err)
	}
	if got := mustReadGuide(t, dir, "Guide.md").Tags; !slices.Equal(got, []string{"b", "c"}) {
		t.Errorf("tags = %v", got)
	}
}

func TestGuideEditsKeepTheOtherBytes(t *testing.T) {
	const meta = "prerequisites: []\nsub_guides: []\nscope: definition\ntags:\n    - new\n"
	crlf := func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }
	for name, tt := range map[string]struct{ content, want string }{
		"LF":                       {"---\nscope: definition\n---\n\n# Body\n", "---\n" + meta + "---\n\n# Body\n"},
		"CRLF":                     {crlf("---\nscope: definition\n---\n# Body\n"), crlf("---\n" + meta + "---\n# Body\n")},
		"byte order mark":          {"\uFEFF---\nscope: definition\n---\n# Body\n", "\uFEFF---\n" + meta + "---\n# Body\n"},
		"LF with CRLF in the body": {"---\nscope: definition\n---\none\r\ntwo\n", "---\n" + meta + "---\none\r\ntwo\n"},
		"CRLF with LF in the body": {crlf("---\nscope: definition\n---\n") + "one\ntwo\r\n", crlf("---\n"+meta+"---\n") + "one\ntwo\r\n"},
		"no final newline":         {"---\nscope: definition\n---\n# Body", "---\n" + meta + "---\n# Body"},
		"no body":                  {"---\nscope: definition\n---", "---\n" + meta + "---"},
		"rule in the body":         {"---\nscope: definition\n---\none\n\n---\n\ntwo\n---\n", "---\n" + meta + "---\none\n\n---\n\ntwo\n---\n"},
		"spaces at the delimiters": {"--- \nscope: definition\n---\t\n# Body \n\n\n", "--- \n" + meta + "---\t\n# Body \n\n\n"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeGraph(t, map[string]string{"Guide.md": tt.content})
			if err := AddTags(dir, "Guide", []string{"new"}); err != nil {
				t.Fatal(err)
			}
			if got := readGraph(t, dir)["Guide.md"]; got != tt.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestBadItemSavesNothing(t *testing.T) {
	dir := linkGraph(t)
	if _, err := LinkGuides(dir, "Parent", []string{"Other"}, []SubGuideDTO{{Guide: "Child"}}); err != nil {
		t.Fatal(err)
	}
	if err := AddTags(dir, "Parent", []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}

	link := func(prereqs []string, subGuides ...SubGuideDTO) func() error {
		return func() error {
			saved, err := LinkGuides(dir, "Parent", prereqs, subGuides)
			if err != nil && saved != nil {
				t.Errorf("a failed edit returned %v", saved)
			}
			return err
		}
	}
	for name, tt := range map[string]struct {
		edit func() error
		want string
	}{
		"missing prerequisite":      {link([]string{"Third", "Nope"}), "prerequisite guide 'Nope' does not exist"},
		"prerequisite scope":        {link([]string{"Third", "Child"}), "with mismatched scope: 'definition'"},
		"same prerequisite twice":   {link([]string{"Third", "Third"}), "prerequisite 'Third' is already linked to 'Parent'"},
		"missing sub-guide":         {link([]string{"Third"}, SubGuideDTO{Guide: "Nope"}), "subguide 'Nope' does not exist"},
		"sub-guide scope":           {link(nil, SubGuideDTO{Guide: "Sibling"}, SubGuideDTO{Guide: "Explanation"}), "Sub-guides must have a strictly smaller scope"},
		"sub-guide segment":         {link(nil, SubGuideDTO{Guide: "Sibling"}, SubGuideDTO{Guide: "Child", Segment: "1-9"}), "exceeds parent guide body line count (3)"},
		"unlinked prerequisite":     {func() error { return UnlinkGuides(dir, "Parent", []string{"Other", "Nope"}, nil) }, "prerequisite 'Nope' not found in Parent"},
		"unlinked sub-guide":        {func() error { return UnlinkGuides(dir, "Parent", []string{"Other"}, []string{"Child", "Nope"}) }, "subguide 'Nope' not found in Parent"},
		"tag that the guide lacks":  {func() error { return RemoveTags(dir, "Parent", []string{"a", "z"}) }, "tag 'z' not found in Parent"},
		"tag that is removed twice": {func() error { return RemoveTags(dir, "Parent", []string{"a", "a"}) }, "tag 'a' not found in Parent"},
	} {
		t.Run(name, func(t *testing.T) { refuses(t, dir, tt.want, tt.edit) })
	}
}

func TestLinkingRefusesACycle(t *testing.T) {
	dir := linkGraph(t)
	if _, err := LinkGuides(dir, "Other", []string{"Parent"}, nil); err != nil {
		t.Fatal(err)
	}
	refuses(t, dir, "linking prerequisite 'Other' to 'Parent' creates a cycle: cycle detected in graph: Other -> Parent -> Other", func() error {
		_, err := LinkGuides(dir, "Parent", []string{"Third", "Other"}, nil)
		return err
	})
}

func TestEditsRefuseProblemGuides(t *testing.T) {
	dir := writeGraph(t, map[string]string{
		"Good.md":     guideText("definition", "text\n"),
		"Plain.md":    "# No frontmatter\n",
		"Unclosed.md": "---\nscope: definition\n# Text\n",
		"Broken.md":   "---\nscope: [definition\n---\n# Text\n",
		"a/Twice.md":  guideText("definition", "one\n"),
		"b/Twice.md":  guideText("definition", "two\n"),
		"a/Case.md":   guideText("definition", "one\n"),
		"b/case.md":   guideText("definition", "two\n"),
	})
	for id, want := range map[string]string{
		"Nope":     "guide 'Nope' does not exist",
		"Plain":    "missing YAML frontmatter in ",
		"Unclosed": "unclosed YAML frontmatter in ",
		"Broken":   "invalid frontmatter in ",
		"Twice":    "duplicate guide ID 'Twice': found in a/Twice.md and b/Twice.md",
	} {
		t.Run(id, func(t *testing.T) {
			for name, edit := range map[string]func() error{
				"AddTags":      func() error { return AddTags(dir, id, []string{"new"}) },
				"RemoveTags":   func() error { return RemoveTags(dir, id, []string{"new"}) },
				"UnlinkGuides": func() error { return UnlinkGuides(dir, id, []string{"Good"}, nil) },
				"LinkGuides":   func() error { _, err := LinkGuides(dir, id, []string{"Good"}, nil); return err },
			} {
				t.Run(name, func(t *testing.T) { refuses(t, dir, want, edit) })
			}
			t.Run("as a prerequisite", func(t *testing.T) {
				refuses(t, dir, want, func() error { _, err := LinkGuides(dir, "Good", []string{id}, nil); return err })
			})
			t.Run("as a sub-guide", func(t *testing.T) {
				refuses(t, dir, strings.Replace(want, "guide 'Nope'", "subguide 'Nope'", 1), func() error {
					_, err := LinkGuides(dir, "Good", nil, []SubGuideDTO{{Guide: id}})
					return err
				})
			})
			t.Run("in a tour", func(t *testing.T) {
				if err := CreateTour(dir, TourDTO{Name: "Tour of " + id}); err != nil {
					t.Fatal(err)
				}
				refuses(t, dir, want, func() error { return AddGuidesToTour(dir, "Tour of "+id, []string{"Good", id}) })
			})
		})
	}

	// A name that differs only in case belongs to another guide.
	if err := AddTags(dir, "case", []string{"new"}); err != nil {
		t.Fatal(err)
	}
	if files := readGraph(t, dir); strings.Contains(files["a/Case.md"], "new") || !strings.Contains(files["b/case.md"], "new") {
		t.Errorf("the wrong guide changed: %q and %q", files["a/Case.md"], files["b/case.md"])
	}
}

func TestGuideEditsUseTheOldManifestName(t *testing.T) {
	dir := writeGraph(t, map[string]string{"quest.yaml": editManifestText, "Guide.md": guideText("definition", "")})
	if err := AddTags(dir, "Guide", []string{"new"}); err != nil {
		t.Fatal(err)
	}
	if got := mustReadGuide(t, dir, "Guide.md").Tags; !slices.Equal(got, []string{"new"}) {
		t.Errorf("tags = %v", got)
	}
}

func TestEditsAtTheSameTimeKeepEachOther(t *testing.T) {
	const count = 20
	files := map[string]string{
		"manifest.yaml": "title: Test\nscopes: [definition]\ntours:\n  - name: Tour\n    guides: []\n",
		"Guide.md":      guideText("definition", "text\n"),
	}
	var want []string
	for i := range count {
		id := fmt.Sprintf("G%02d", i)
		want = append(want, id)
		files[id+".md"] = guideText("definition", "text\n")
	}
	dir := writeGraph(t, files)

	var wg sync.WaitGroup
	for _, id := range want {
		wg.Go(func() {
			if err := AddTags(dir, "Guide", []string{id}); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if err := AddGuidesToTour(dir, "Tour", []string{id}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	if got := slices.Sorted(slices.Values(mustReadGuide(t, dir, "Guide.md").Tags)); !slices.Equal(got, want) {
		t.Errorf("tags = %v", got)
	}
	manifest, err := LoadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := slices.Sorted(slices.Values(manifest.Tours[0].Guides)); !slices.Equal(got, want) {
		t.Errorf("tour guides = %v", got)
	}
}

func TestEditsWaitForTheLock(t *testing.T) {
	files := map[string]string{
		"manifest.yaml": "title: Test\nscopes: [definition, description]\ntours:\n  - name: Tour\n    guides: [Child]\n",
		"Guide.md":      "---\nscope: description\nsub_guides: [{guide: Child}]\ntags: [old]\n---\n",
		"Child.md":      guideText("definition", ""),
		"Sibling.md":    guideText("definition", ""),
		"Plain.md":      "# Plain\n",
	}
	for name, edit := range map[string]func(dir string) error{
		"LinkGuides": func(dir string) error {
			_, err := LinkGuides(dir, "Guide", nil, []SubGuideDTO{{Guide: "Sibling"}})
			return err
		},
		"UnlinkGuides":        func(dir string) error { return UnlinkGuides(dir, "Guide", nil, []string{"Child"}) },
		"AddTags":             func(dir string) error { return AddTags(dir, "Guide", []string{"new"}) },
		"RemoveTags":          func(dir string) error { return RemoveTags(dir, "Guide", []string{"old"}) },
		"CreateTour":          func(dir string) error { return CreateTour(dir, TourDTO{Name: "New"}) },
		"DeleteTour":          func(dir string) error { return DeleteTour(dir, "Tour") },
		"AddGuidesToTour":     func(dir string) error { return AddGuidesToTour(dir, "Tour", []string{"Guide"}) },
		"RemoveGuideFromTour": func(dir string) error { return RemoveGuideFromTour(dir, "Tour", "Child") },
		"PrependFrontmatter": func(dir string) error {
			return PrependFrontmatter(dir, filepath.Join(dir, "Plain.md"), GuideMetadata{Scope: "definition"})
		},
		"CreateGuideFile": func(dir string) error {
			return CreateGuideFile(dir, filepath.Join(dir, "New.md"), GuideMetadata{Scope: "definition"}, "Text\n")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := writeGraph(t, files)
			unlock, err := graphlock.Lock(dir)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { done <- edit(dir) }()
			select {
			case err := <-done:
				unlock()
				t.Fatalf("the edit didn't wait for the lock (error: %v)", err)
			case <-time.After(100 * time.Millisecond):
			}
			before := readGraph(t, dir)
			unlock()
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if maps.Equal(before, readGraph(t, dir)) {
				t.Error("the edit changed nothing")
			}
		})
	}
}

func TestValidateLinks(t *testing.T) {
	guide := func(scope string, body string, prereqs ...string) GuideDetailDTO {
		return GuideDetailDTO{Scope: scope, Body: body, LineCount: countBodyLines(body), Prerequisites: prereqs}
	}
	guides := map[string]GuideDetailDTO{
		"Def1":  guide("definition", "text"),
		"Def2":  guide("definition", "text", "Def1"),
		"Desc1": guide("description", "# Parent\n\n## Section\nText."),
		"Desc2": guide("description", "text"),
		"Exp1":  guide("explanation", "one\ntwo"),
		"Odd":   guide("nope", "text"),
	}
	strict := &GraphDTO{Scopes: []string{"definition", "description", "explanation"}}
	relaxed := &GraphDTO{Scopes: strict.Scopes, RelaxedSubguides: true}

	for _, tt := range []struct{ source, prereq, want string }{
		{"Desc1", "Desc2", ""},
		{"Nope", "Def1", "guide 'Nope' does not exist"},
		{"Def1", "Nope", "prerequisite guide 'Nope' does not exist"},
		{"Def1", "Def1", "guide cannot be a prerequisite of itself"},
		{"Def1", "Desc1", "guide 'Def1' (scope: 'definition') has prerequisite 'Desc1' with mismatched scope: 'description'. Horizontal edges must have exactly identical scope"},
		{"Def2", "Def1", "prerequisite 'Def1' is already linked to 'Def2'"},
		{"Def1", "Def2", "linking prerequisite 'Def2' to 'Def1' creates a cycle: cycle detected in graph: Def1 -> Def2 -> Def1"},
	} {
		if got := errorText(ValidatePrerequisiteLink(guides, strict, tt.source, tt.prereq)); got != tt.want {
			t.Errorf("prerequisite %s of %s: got %q, want %q", tt.prereq, tt.source, got, tt.want)
		}
	}

	const pastEnd = "exceeds parent guide body line count (4)"
	for _, tt := range []struct {
		manifest                   *GraphDTO
		parent, sub, segment, want string
	}{
		{strict, "Desc1", "Def1", "", ""},
		{strict, "Desc1", "Def1", "1-4", ""},
		{strict, "Desc1", "Def1", "1-2, 3-4,", ""},
		{strict, "Desc1", "Def1", "## Section", ""},
		{relaxed, "Exp1", "Def1", "1-2", ""},
		{strict, "Nope", "Def1", "", "parent guide 'Nope' does not exist"},
		{strict, "Desc1", "Nope", "", "subguide 'Nope' does not exist"},
		{strict, "Desc1", "Desc1", "", "guide cannot be a subguide of itself"},
		{strict, "Odd", "Def1", "", "parent guide 'Odd' has invalid scope 'nope'"},
		{strict, "Desc1", "Odd", "", "subguide 'Odd' has invalid scope 'nope'"},
		{strict, "Def1", "Desc1", "", "guide 'Def1' (scope: 'definition') has sub_guide 'Desc1' with invalid scope: 'description'. Sub-guides must have a strictly smaller scope"},
		{strict, "Desc1", "Desc2", "", "Sub-guides must have a strictly smaller scope"},
		{strict, "Exp1", "Def1", "", "guide 'Exp1' (scope: 'explanation') has sub_guide 'Def1' with scope: 'definition', but relaxed_subguides is false. Sub-guides must be exactly one scope level below their parent"},
		{strict, "Desc1", "Def1", "not-a-range", "invalid segment 'not-a-range': "},
		{strict, "Desc1", "Def1", "## Missing", "invalid segment '## Missing': "},
		{strict, "Desc1", "Def1", " , ,", "contains no selectors"},
		{strict, "Desc1", "Def1", "3-5", "segment end line 5 " + pastEnd}, // the final newline doesn't start a line
		{strict, "Desc1", "Def1", "10-12", pastEnd},
		{strict, "Desc1", "Def1", "6", pastEnd},
		{strict, "Desc1", "Def1", "1-2, 8-9", pastEnd},
		{strict, "Desc1", "Def1", "## Section, 20", pastEnd},
	} {
		got := errorText(ValidateSubGuideLink(guides, tt.manifest, tt.parent, tt.sub, tt.segment))
		if (tt.want == "") != (got == "") || !strings.Contains(got, tt.want) {
			t.Errorf("sub-guide %s of %s with segment %q: got %q, want %q", tt.sub, tt.parent, tt.segment, got, tt.want)
		}
	}

	// The two kinds of link can make a cycle together.
	child := guides["Def1"]
	child.Prerequisites = []string{"Def2"}
	mixed := map[string]GuideDetailDTO{"Desc1": guides["Desc1"], "Def1": child, "Def2": {Scope: "definition", SubGuides: []SubGuideDTO{{Guide: "Desc1"}}}}
	const wantCycle = "linking subguide 'Def1' to 'Desc1' creates a cycle: cycle detected in graph: Def1 -> Def2 -> Desc1 -> Def1"
	if got := errorText(ValidateSubGuideLink(mixed, strict, "Desc1", "Def1", "")); got != wantCycle {
		t.Errorf("got %q, want %q", got, wantCycle)
	}
	if len(guides["Desc1"].SubGuides)+len(guides["Desc1"].Prerequisites) != 0 {
		t.Error("checking a link added it")
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
