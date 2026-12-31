package graph

import (
	"reflect"
	"strings"
	"testing"
)

func TestAnalyzeGuideCoverage(t *testing.T) {
	manifest := &GraphDTO{
		Scopes:         []string{"definition", "description"},
		StrictCoverage: true,
	}

	guide := GuideDetailDTO{
		ID:    "TestGuide",
		Scope: "description",
		SubGuides: []SubGuideDTO{
			{Guide: "Def1", Segment: "2-3"},
		},
		Body: "\nLine 2\nLine 3\nLine 4", // 4 lines
	}

	report, err := AnalyzeGuideCoverage(guide, manifest)
	if err != nil {
		t.Fatalf("AnalyzeGuideCoverage() unexpected error: %v", err)
	}

	if report.TotalBodyLines != 4 {
		t.Errorf("expected 4 total body lines, got %d", report.TotalBodyLines)
	}
	if report.CoveredLines != 2 {
		t.Errorf("expected 2 covered lines, got %d", report.CoveredLines)
	}
	if report.UnmappedLines != 2 {
		t.Errorf("expected 2 unmapped lines, got %d", report.UnmappedLines)
	}
	if len(report.Lines) != 4 {
		t.Fatalf("expected 4 lines in report, got %d", len(report.Lines))
	}
	if len(report.Lines[1].SubGuides) != 1 || report.Lines[1].SubGuides[0] != "Def1" {
		t.Errorf("expected Def1 on line 2, got %v", report.Lines[1].SubGuides)
	}
}

func TestAnalyzeGuideCoverage_ResilientSegments(t *testing.T) {
	body := strings.Join([]string{
		"# Title",
		"<!-- @alpha -->",
		"Alpha line.",
		"<!-- /@alpha -->",
		"## Beta",
		"Beta line.",
	}, "\n")

	guide := GuideDetailDTO{
		ID:        "Parent",
		Body:      body,
		LineCount: countBodyLines(body),
		Scope:     "explanation",
		SubGuides: []SubGuideDTO{
			{Guide: "Alpha", Segment: "@alpha"},
			{Guide: "Beta", Segment: "## Beta"},
		},
	}

	report, err := AnalyzeGuideCoverage(guide, &GraphDTO{StrictCoverage: false})
	if err != nil {
		t.Fatalf("AnalyzeGuideCoverage failed: %v", err)
	}
	// Covered = lines 2-4 (@alpha) + lines 5-6 (## Beta) = 5; Unmapped = line 1 (# Title) = 1
	if report.TotalBodyLines != 6 || report.CoveredLines != 5 || report.UnmappedLines != 1 || report.OverlappingLines != 0 {
		t.Fatalf("unexpected coverage stats: %+v", report)
	}
}

func TestAnalyzeGuideCoverage_Lines(t *testing.T) {
	const body = "one\ntwo\n## End\nfour\n" // The last line is blank
	tests := []struct {
		name string
		subs []SubGuideDTO
		want [][]string // sub-guides on each line
	}{
		{"none", nil, [][]string{nil, nil, nil, nil, nil}},
		{"without a segment", []SubGuideDTO{{"A", ""}}, [][]string{nil, nil, nil, nil, nil}},
		{"overlap", []SubGuideDTO{{"A", "1-2"}, {"B", "2"}}, [][]string{{"A"}, {"A", "B"}, nil, nil, nil}},
		{"heading reaches the blank last line", []SubGuideDTO{{"A", "## End"}}, [][]string{nil, nil, {"A"}, {"A"}, {"A"}}},
		{"range far past the body", []SubGuideDTO{{"A", "4-9000000000000000000"}}, [][]string{nil, nil, nil, {"A"}, {"A"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report, err := AnalyzeGuideCoverage(GuideDetailDTO{Body: body, SubGuides: tt.subs}, &GraphDTO{})
			if err != nil {
				t.Fatal(err)
			}
			var got [][]string
			covered, overlapping := 0, 0
			for i, line := range report.Lines {
				got = append(got, line.SubGuides)
				if len(tt.want[i]) > 0 {
					covered++
				}
				if len(tt.want[i]) > 1 {
					overlapping++
				}
				if line.IsOverlap != (len(tt.want[i]) > 1) {
					t.Errorf("line %d: overlap = %v", line.LineNumber, line.IsOverlap)
				}
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("lines = %q, want %q", got, tt.want)
			}
			if report.CoveredLines != covered || report.OverlappingLines != overlapping || report.UnmappedLines != 5-covered {
				t.Errorf("unexpected totals: %+v", report)
			}
		})
	}

	if _, err := AnalyzeGuideCoverage(GuideDetailDTO{Body: body, SubGuides: []SubGuideDTO{{"A", "@missing"}}}, &GraphDTO{}); err == nil {
		t.Error("no error for a segment that can't be resolved")
	}
}
