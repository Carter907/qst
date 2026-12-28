package graph

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSavingUsesTheManifestThatWasRead(t *testing.T) {
	const manifest = "title: Test\nscopes: [definition]\ntours:\n  - name: Tour\n    guides: [Guide]\n"
	tours := func(tours ...TourConfig) []TourConfig { return tours }
	edits := []struct {
		name string
		edit func(dir string) error
		want []TourConfig
	}{
		{"create tour", func(dir string) error { return CreateTour(dir, TourConfig{Name: "New"}) },
			tours(TourConfig{"Tour", []string{"Guide"}}, TourConfig{"New", []string{}})},
		{"add to tour", func(dir string) error { return AddGuideToTour(dir, "Tour", "Other") },
			tours(TourConfig{"Tour", []string{"Guide", "Other"}})},
		{"remove from tour", func(dir string) error { return RemoveGuideFromTour(dir, "Tour", "Guide") },
			tours(TourConfig{"Tour", []string{}})},
		{"delete tour", func(dir string) error { return DeleteTour(dir, "Tour") }, nil},
		{"rename guide", func(dir string) error { _, err := RenameGuide(dir, "Guide", "Renamed"); return err },
			tours(TourConfig{"Tour", []string{"Renamed"}})},
		{"delete guide", func(dir string) error { _, _, err := DeleteGuide(dir, "Guide", false); return err },
			tours(TourConfig{"Tour", []string{}})},
	}

	for _, filename := range []string{"manifest.yaml", "quest.yaml"} {
		for _, tt := range edits {
			t.Run(filename+"/"+tt.name, func(t *testing.T) {
				dir := writeFormatGraph(t, filename, manifest)
				if err := tt.edit(dir); err != nil {
					t.Fatal(err)
				}

				manifests, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
				if err != nil {
					t.Fatal(err)
				}
				if want := []string{filepath.Join(dir, filename)}; !slices.Equal(manifests, want) {
					t.Fatalf("manifests = %v, want %v", manifests, want)
				}
				config, err := ParseConfig(dir)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.EqualFunc(config.Tours, tt.want, func(a, b TourConfig) bool {
					return a.Name == b.Name && slices.Equal(a.Guides, b.Guides)
				}) {
					t.Errorf("tours = %v, want %v", config.Tours, tt.want)
				}
			})
		}
	}
}

func TestManifestYAMLWinsOverQuestYAML(t *testing.T) {
	const quest = "title: Unused\nscopes: [definition]\n"
	dir := writeFormatGraph(t, "manifest.yaml", "title: Used\nscopes: [definition]\n")
	questPath := filepath.Join(dir, "quest.yaml")
	if err := os.WriteFile(questPath, []byte(quest), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := CreateTour(dir, TourConfig{Name: "Tour"}); err != nil {
		t.Fatal(err)
	}
	config, err := ParseConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if config.Title != "Used" || len(config.Tours) != 1 {
		t.Errorf("unexpected manifest: %+v", config)
	}
	if got, err := os.ReadFile(questPath); err != nil || string(got) != quest {
		t.Errorf("quest.yaml changed: %q, %v", got, err)
	}
}
