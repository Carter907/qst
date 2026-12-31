package graph

import (
	"testing"
)

func TestSavingToursKeepsTheRestOfTheManifest(t *testing.T) {
	const manifest = "# Mine\ntitle: Test\nscopes: [definition]\ntours:\n  # one\n  - name: A # short\n    guides: [Guide]\n  # two\n  - name: B\n    guides: [Guide, Other, Guide]\n"
	tests := []struct {
		name, manifest string
		edit           func(dir string) error
		want           string
	}{
		{
			"comments and style",
			"# Agreed with Sam\ntitle: \"A: demo\" # shown on the site\nscopes: [definition, description]\n# Reading orders\ntours:\n    # for newcomers\n    - name: Old\n      guides: [Guide]\n# The end\n",
			createNew,
			"# Agreed with Sam\ntitle: \"A: demo\" # shown on the site\nscopes: [definition, description]\n# Reading orders\ntours:\n    # for newcomers\n    - name: Old\n      guides: [Guide]\n    - name: New\n      guides: []\n# The end\n",
		},
		{
			"no tours yet",
			"title: Test # mine\n",
			createNew,
			"title: Test # mine\ntours:\n  - name: New\n    guides: []\n",
		},
		{
			"unknown fields",
			"title: Test # mine\nadherences: [strict]\ntours: []\n",
			createNew,
			"title: Test # mine\ntours:\n  - name: New\n    guides: []\n",
		},
		{
			// Dropping the unknown field on its own would leave scopes pointing at nothing.
			"anchor in an unknown field",
			"base: &base [definition]\ntitle: Test # mine\nscopes: *base\n",
			createNew,
			"title: Test\ndescription: \"\"\nscopes:\n  - definition\nrelaxed_subguides: false\nstrict_coverage: false\nrequire_subguides: false\ntours:\n  - name: New\n    guides: []\n",
		},
		{
			// Dropping the merge key on its own would lose the title without an error.
			"merge key",
			"base: &base\n  title: Test\n<<: *base\nscopes: [definition] # mine\n",
			createNew,
			"title: Test\ndescription: \"\"\nscopes:\n  - definition\nrelaxed_subguides: false\nstrict_coverage: false\nrequire_subguides: false\ntours:\n  - name: New\n    guides: []\n",
		},
		{
			"deleted tour",
			manifest,
			func(dir string) error { return DeleteTour(dir, "A") },
			"# Mine\ntitle: Test\nscopes: [definition]\ntours:\n  # two\n  - name: B\n    guides: [Guide, Other, Guide]\n",
		},
		{
			"added guide",
			manifest,
			func(dir string) error { return AddGuidesToTour(dir, "A", []string{"Guide", "Other", "Other"}) },
			"# Mine\ntitle: Test\nscopes: [definition]\ntours:\n  - name: A\n    guides:\n      - Guide\n      - Other\n  # two\n  - name: B\n    guides: [Guide, Other, Guide]\n",
		},
		{
			"guide that the tour has",
			manifest,
			func(dir string) error { return AddGuidesToTour(dir, "A", []string{"Guide"}) },
			manifest,
		},
		{
			"removed guide",
			manifest,
			func(dir string) error { return RemoveGuideFromTour(dir, "B", "Guide") },
			"# Mine\ntitle: Test\nscopes: [definition]\ntours:\n  # one\n  - name: A # short\n    guides: [Guide]\n  - name: B\n    guides:\n      - Other\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeCommentGraph(t, tt.manifest)
			if err := tt.edit(dir); err != nil {
				t.Fatal(err)
			}
			if got := readManifestFile(t, dir); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func createNew(dir string) error {
	return CreateTour(dir, TourDTO{Name: "New"})
}

func TestTourEditsRefuseBadInput(t *testing.T) {
	dir := writeCommentGraph(t, "title: Test\nscopes: [definition]\ntours:\n  - name: Tour\n    guides: [Guide, Gone]\n")
	for name, tt := range map[string]struct {
		edit func() error
		want string
	}{
		"blank name":               {func() error { return CreateTour(dir, TourDTO{Name: " "}) }, "tour name cannot be empty"},
		"existing name":            {func() error { return CreateTour(dir, TourDTO{Name: "Tour"}) }, "tour 'Tour' already exists"},
		"existing name and spaces": {func() error { return CreateTour(dir, TourDTO{Name: "Tour "}) }, "tour 'Tour ' already exists"},
		"delete":                   {func() error { return DeleteTour(dir, "Nope") }, "tour 'Nope' not found"},
		"add to a missing tour":    {func() error { return AddGuidesToTour(dir, "Nope", []string{"Guide"}) }, "tour 'Nope' not found"},
		"add a missing guide":      {func() error { return AddGuidesToTour(dir, "Tour", []string{"Other", "Nope"}) }, "guide 'Nope' does not exist"},
		"remove from missing tour": {func() error { return RemoveGuideFromTour(dir, "Nope", "Guide") }, "tour 'Nope' not found"},
		"remove a missing guide":   {func() error { return RemoveGuideFromTour(dir, "Tour", "Other") }, "guide 'Other' not found in tour 'Tour'"},
	} {
		t.Run(name, func(t *testing.T) { refuses(t, dir, tt.want, tt.edit) })
	}

	if err := RemoveGuideFromTour(dir, "Tour", "Gone"); err != nil {
		t.Errorf("a guide that no longer exists can't be removed: %v", err)
	}
}

func TestTourEditsUseTheOldManifestName(t *testing.T) {
	dir := writeGraph(t, map[string]string{"quest.yaml": "title: Test # mine\nscopes: [definition]\n"})
	if err := createNew(dir); err != nil {
		t.Fatal(err)
	}
	files := readGraph(t, dir)
	if want := "title: Test # mine\nscopes: [definition]\ntours:\n  - name: New\n    guides: []\n"; len(files) != 1 || files["quest.yaml"] != want {
		t.Errorf("got %q", files)
	}
}
