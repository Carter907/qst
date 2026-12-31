package workspace

import (
	"slices"
	"testing"

	"github.com/Carter907/qst/engine/curriculum"
)

// Course files are often private, so someone else's copy of a graph lacks them.
func TestSaveCurriculumWithMissingMaterials(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "manifest.yaml", "title: Test\nscopes: [concept]\n")
	writeFile(t, dir, "Loops.md", "---\nscope: concept\nprerequisites: []\nsub_guides: []\n---\n# Loops\n")
	writeFile(t, dir, "curriculums/c.yaml",
		"title: C\nunits:\n  - {id: u1, title: One, materials: [{path: .materials/gone.pdf}, {path: Loops.md}]}\n")

	res, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, issue := range res.Issues {
		codes = append(codes, issue.Severity+" "+issue.Code)
	}
	slices.Sort(codes)
	want := []string{"error curriculum_invalid_material", "error curriculum_missing_material"}
	if !slices.Equal(codes, want) {
		t.Errorf("Check found %v, want %v", codes, want)
	}

	input, err := curriculum.GetInput(dir, "c")
	if err != nil {
		t.Fatal(err)
	}
	input.Title = "Edited"
	saved, warnings, err := SaveCurriculum(dir, "", *input)
	if err != nil {
		t.Fatalf("an edit should keep the materials already listed: %v", err)
	}
	if saved.Title != "Edited" || len(warnings) != 2 {
		t.Errorf("saved title %q with warnings %q, want Edited and two", saved.Title, warnings)
	}

	input.BaseRevision = saved.Revision
	input.Units[0].Materials = append(input.Units[0].Materials, curriculum.MaterialInputDTO{Path: ".materials/new.pdf"})
	if _, _, err := SaveCurriculum(dir, "", *input); err == nil {
		t.Error("adding a material that doesn't exist should fail")
	}
}
