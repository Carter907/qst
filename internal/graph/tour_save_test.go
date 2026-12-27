package graph

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSavingToursKeepsTheRestOfTheManifest(t *testing.T) {
	tests := []struct {
		name, manifest, want string
	}{
		{
			"comments and style",
			"# Agreed with Sam\ntitle: \"A: demo\" # shown on the site\nscopes: [definition, description]\n# Reading orders\ntours:\n    # for newcomers\n    - name: Old\n      guides: [Guide]\n# The end\n",
			"# Agreed with Sam\ntitle: \"A: demo\" # shown on the site\nscopes: [definition, description]\n# Reading orders\ntours:\n    - name: Old\n      guides:\n        - Guide\n    - name: New\n      guides: []\n# The end\n",
		},
		{
			"no tours yet",
			"title: Test # mine\n",
			"title: Test # mine\ntours:\n    - name: New\n      guides: []\n",
		},
		{
			"unknown fields",
			"title: Test # mine\nadherences: [strict]\ntours: []\n",
			"title: Test # mine\ntours:\n    - name: New\n      guides: []\n",
		},
		{
			// Dropping the unknown field on its own would leave scopes pointing at nothing.
			"anchor in an unknown field",
			"base: &base [definition]\ntitle: Test # mine\nscopes: *base\n",
			"title: Test\ndescription: \"\"\nscopes:\n    - definition\nrelaxed_subguides: false\nstrict_coverage: false\nrequire_subguides: false\ntours:\n    - name: New\n      guides: []\n",
		},
		{
			// Dropping the merge key on its own would lose the title without an error.
			"merge key",
			"base: &base\n  title: Test\n<<: *base\nscopes: [definition] # mine\n",
			"title: Test\ndescription: \"\"\nscopes:\n    - definition\nrelaxed_subguides: false\nstrict_coverage: false\nrequire_subguides: false\ntours:\n    - name: New\n      guides: []\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeFormatGraph(t, "manifest.yaml", tt.manifest)
			if err := CreateTour(dir, TourConfig{Name: "New"}); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(dir, "manifest.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}
