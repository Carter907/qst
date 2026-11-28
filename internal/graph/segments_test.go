package graph

import (
	"strings"
	"testing"
)

func TestResolveSegments_Headings(t *testing.T) {
	body := strings.Join([]string{
		"# Overview",
		"Intro paragraph.",
		"## Sub Details",
		"Details here.",
		"```python",
		"# Overview",
		"## Sub Details",
		"```",
		"# Second Section ##",
		"Second body line.",
		"",
	}, "\n") // trailing newline -> 11 lines, line 11 is empty POSIX EOF line

	tests := []struct {
		name        string
		segment     string
		want        [][2]int
		wantErr     bool
		errContains string
	}{
		{
			name:    "top-level heading includes nested subheading and code block",
			segment: "# Overview",
			want:    [][2]int{{1, 8}},
		},
		{
			name:    "case-insensitive match on H2",
			segment: "## sub details",
			want:    [][2]int{{3, 8}},
		},
		{
			name:    "last heading spans to content end excluding trailing EOF newline",
			segment: "# Second Section",
			want:    [][2]int{{9, 10}},
		},
		{
			name:    "multiple headings comma-separated",
			segment: "## Sub Details, # Second Section",
			want:    [][2]int{{3, 8}, {9, 10}},
		},
		{
			name:        "wrong level does not match",
			segment:     "## Overview",
			wantErr:     true,
			errContains: "not found",
		},
		{
			name:        "missing heading",
			segment:     "# Nonexistent",
			wantErr:     true,
			errContains: "not found",
		},
		{
			name:        "missing space after hash",
			segment:     "#Overview",
			wantErr:     true,
			errContains: "expected space",
		},
		{
			name:        "too many hashes",
			segment:     "####### TooDeep",
			wantErr:     true,
			errContains: "1 to 6",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveSegments(body, tt.segment)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ResolveSegments(%q) error = %v, wantErr %v", tt.segment, err, tt.wantErr)
			}
			if tt.errContains != "" && (err == nil || !strings.Contains(err.Error(), tt.errContains)) {
				t.Fatalf("expected error containing %q, got %v", tt.errContains, err)
			}
			if !tt.wantErr {
				if len(got) != len(tt.want) {
					t.Fatalf("ResolveSegments(%q) = %v, want %v", tt.segment, got, tt.want)
				}
				for i := range got {
					if got[i] != tt.want[i] {
						t.Errorf("ResolveSegments(%q)[%d] = %v, want %v", tt.segment, i, got[i], tt.want[i])
					}
				}
			}
		})
	}
}

func TestResolveSegments_AmbiguousHeading(t *testing.T) {
	body := "## Example\nFirst.\n## example\nSecond.\n"
	_, err := ResolveSegments(body, "## Example")
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("expected ambiguous heading error, got %v", err)
	}
}

func TestResolveSegments_HeadingWithoutTrailingNewline(t *testing.T) {
	body := "# First\nLine 2\n# Second\nLine 4"
	got, err := ResolveSegments(body, "# Second")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != [2]int{3, 4} {
		t.Fatalf("expected [3 4], got %v", got)
	}
}

func TestResolveSegments_Markers(t *testing.T) {
	body := strings.Join([]string{
		"<!-- @intro -->",
		"Opening prose.",
		"<!-- /@intro -->",
		"<!-- regular comment ignored -->",
		"~~~markdown",
		"<!-- @intro -->",
		"ignored inside tilde fence",
		"<!-- /@intro -->",
		"~~~",
		"<!--@intro-->",
		"Second span for intro.",
		"<!--/@intro-->",
		"",
	}, "\n")

	got, err := ResolveSegments(body, "@intro")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := [][2]int{{1, 3}, {10, 12}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %v, want %v", got, want)
	}

	// Non-existent marker fails
	if _, err := ResolveSegments(body, "@missing"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected not found error, got %v", err)
	}

	// Invalid marker selector fails
	if _, err := ResolveSegments(body, "@bad id"); err == nil || !strings.Contains(err.Error(), "invalid marker selector") {
		t.Fatalf("expected invalid marker selector error, got %v", err)
	}
}

func TestResolveSegmentDetails_MixedSelectors(t *testing.T) {
	body := strings.Join([]string{
		"# Intro",
		"Overview text.",
		"<!-- @detail -->",
		"Specific detail.",
		"<!-- /@detail -->",
		"Final standalone line.",
	}, "\n")

	details, err := ResolveSegmentDetails(body, "# Intro, @detail, 6")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(details) != 3 {
		t.Fatalf("expected 3 details, got %d: %+v", len(details), details)
	}
	if details[0] != (ResolvedSegment{StartLine: 1, EndLine: 6, Selector: "# Intro", IsLine: false}) {
		t.Errorf("detail[0] = %+v", details[0])
	}
	if details[1] != (ResolvedSegment{StartLine: 3, EndLine: 5, Selector: "@detail", IsLine: false}) {
		t.Errorf("detail[1] = %+v", details[1])
	}
	if details[2] != (ResolvedSegment{StartLine: 6, EndLine: 6, Selector: "6", IsLine: true}) {
		t.Errorf("detail[2] = %+v", details[2])
	}
}

func TestValidateBodyMarkers_Errors(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		referenced  map[string]bool
		errContains string
	}{
		{
			name:        "unclosed marker",
			body:        "<!-- @foo -->\nhello\n",
			referenced:  map[string]bool{"foo": true},
			errContains: "unclosed segment marker '@foo'",
		},
		{
			name:        "unmatched closing marker",
			body:        "hello\n<!-- /@foo -->\n",
			referenced:  map[string]bool{"foo": true},
			errContains: "unmatched closing segment marker '/@foo'",
		},
		{
			name:        "nested same-id marker",
			body:        "<!-- @foo -->\n<!-- @foo -->\nhello\n<!-- /@foo -->\n",
			referenced:  map[string]bool{"foo": true},
			errContains: "nested segment marker '@foo'",
		},
		{
			name:        "empty marker adjacent lines",
			body:        "<!-- @foo -->\n<!-- /@foo -->\n",
			referenced:  map[string]bool{"foo": true},
			errContains: "empty segment marker '@foo'",
		},
		{
			name:        "empty marker whitespace-only lines",
			body:        "<!-- @foo -->\n   \n\t\n<!-- /@foo -->\n",
			referenced:  map[string]bool{"foo": true},
			errContains: "empty segment marker '@foo'",
		},
		{
			name:        "invalid opening marker syntax",
			body:        "<!-- @bad id -->\nhello\n<!-- /@bad id -->\n",
			referenced:  map[string]bool{},
			errContains: "invalid opening segment marker",
		},
		{
			name:        "unreferenced marker",
			body:        "<!-- @orphan -->\nhello\n<!-- /@orphan -->\n",
			referenced:  map[string]bool{},
			errContains: "unreferenced segment marker '@orphan'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateBodyMarkers(tt.body, tt.referenced)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.errContains)
			}
			if !strings.Contains(err.Error(), tt.errContains) {
				t.Fatalf("expected error containing %q, got %v", tt.errContains, err)
			}
		})
	}
}

func TestValidateGraph_ResilientSegmentsAndStrictCoverage(t *testing.T) {
	strictConfig := Manifest{
		Scopes:         []string{"definition", "explanation"},
		Adherences:     []string{"introductory", "detailed"},
		StrictCoverage: true,
	}

	t.Run("strict coverage passes with headings and markers", func(t *testing.T) {
		body := strings.Join([]string{
			"## Part One",
			"Covers concept A.",
			"",
			"<!-- @part_two -->",
			"Covers concept B.",
			"<!-- /@part_two -->",
			"",
		}, "\n")
		// Split on \n produces 7 elements (line 7 is trailing EOF empty line)
		guides := map[string]Guide{
			"Parent": {
				ID:         "Parent",
				HasContent: true,
				Body:       body,
				LineCount:  len(strings.Split(body, "\n")),
				Metadata: GuideMetadata{
					Scope: "explanation",
					SubGuides: []SubGuideRelation{
						{Guide: "SubA", Adherence: "introductory", Segment: "## Part One"},
						{Guide: "SubB", Adherence: "detailed", Segment: "@part_two"},
					},
				},
			},
			"SubA": {ID: "SubA", HasContent: true, Metadata: GuideMetadata{Scope: "definition"}},
			"SubB": {ID: "SubB", HasContent: true, Metadata: GuideMetadata{Scope: "definition"}},
		}

		// Wait: ## Part One runs to EOF since there is no next ## heading, overlapping @part_two!
		// That should fail with overlap! Let's verify overlap detection first.
		err := ValidateGraph(guides, strictConfig)
		if err == nil || !strings.Contains(err.Error(), "overlapping") {
			t.Fatalf("expected overlap error when heading encompasses marker, got %v", err)
		}

		// Now separate into two headings + marker inside second heading, or two adjacent markers.
		body2 := strings.Join([]string{
			"<!-- @part_one -->",
			"Covers concept A.",
			"<!-- /@part_one -->",
			"## Part Two",
			"Covers concept B.",
			"",
		}, "\n")
		guides["Parent"] = Guide{
			ID:         "Parent",
			HasContent: true,
			Body:       body2,
			LineCount:  len(strings.Split(body2, "\n")),
			Metadata: GuideMetadata{
				Scope: "explanation",
				SubGuides: []SubGuideRelation{
					{Guide: "SubA", Adherence: "introductory", Segment: "@part_one"},
					{Guide: "SubB", Adherence: "detailed", Segment: "## Part Two"},
				},
			},
		}

		if err := ValidateGraph(guides, strictConfig); err != nil {
			t.Fatalf("expected strict coverage to pass with marker + heading, got %v", err)
		}
	})

	t.Run("unreferenced marker in leaf guide fails validation", func(t *testing.T) {
		body := "<!-- @dangling -->\nSome text.\n<!-- /@dangling -->\n"
		guides := map[string]Guide{
			"Leaf": {
				ID:         "Leaf",
				HasContent: true,
				Body:       body,
				LineCount:  len(strings.Split(body, "\n")),
				Metadata:   GuideMetadata{Scope: "definition"},
			},
		}
		err := ValidateGraph(guides, strictConfig)
		if err == nil || !strings.Contains(err.Error(), "unreferenced segment marker '@dangling'") {
			t.Fatalf("expected unreferenced marker error, got %v", err)
		}
	})
}

func TestAnalyzeGuideCoverage_ResilientSegments(t *testing.T) {
	body := strings.Join([]string{
		"# Title",
		"<!-- @alpha -->",
		"Alpha line.",
		"<!-- /@alpha -->",
		"## Beta",
		"Beta line.",
		"",
	}, "\n")

	guide := Guide{
		ID:         "Parent",
		HasContent: true,
		Body:       body,
		LineCount:  len(strings.Split(body, "\n")),
		Metadata: GuideMetadata{
			Scope: "explanation",
			SubGuides: []SubGuideRelation{
				{Guide: "Alpha", Adherence: "detailed", Segment: "@alpha"},
				{Guide: "Beta", Adherence: "introductory", Segment: "## Beta"},
			},
		},
	}

	report, err := AnalyzeGuideCoverage(guide, Manifest{StrictCoverage: false})
	if err != nil {
		t.Fatalf("AnalyzeGuideCoverage failed: %v", err)
	}
	// TotalBodyLines = 6 (trailing empty line 7 excluded)
	// Covered = lines 2-4 (@alpha) + lines 5-6 (## Beta) = 5; Unmapped = line 1 (# Title) = 1
	if report.TotalBodyLines != 6 || report.CoveredLines != 5 || report.UnmappedLines != 1 || report.OverlappingLines != 0 {
		t.Fatalf("unexpected coverage stats: %+v", report)
	}
}

func TestTopologicalSort_ResilientSegmentNarrativeTieBreaking(t *testing.T) {
	config := Manifest{
		Scopes:     []string{"definition", "explanation"},
		Adherences: []string{"introductory"},
	}
	body := strings.Join([]string{
		"<!-- @second_id -->",
		"Appears earlier in body.",
		"<!-- /@second_id -->",
		"## First Alphabetically",
		"Appears later in body.",
	}, "\n")

	guides := map[string]Guide{
		"Parent": {
			ID:         "Parent",
			HasContent: true,
			Body:       body,
			LineCount:  5,
			Metadata: GuideMetadata{
				Scope: "explanation",
				SubGuides: []SubGuideRelation{
					{Guide: "Alpha", Adherence: "introductory", Segment: "## First Alphabetically"},
					{Guide: "Zebra", Adherence: "introductory", Segment: "@second_id"},
				},
			},
		},
		"Alpha": {ID: "Alpha", HasContent: true, Metadata: GuideMetadata{Scope: "definition"}},
		"Zebra": {ID: "Zebra", HasContent: true, Metadata: GuideMetadata{Scope: "definition"}},
	}

	path, err := PrerequisitePath("Parent", guides, config, PathOptions{})
	if err != nil {
		t.Fatalf("PrerequisitePath failed: %v", err)
	}
	if len(path.Steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(path.Steps))
	}
	// Zebra (@second_id at line 1) must precede Alpha (## First Alphabetically at line 4)
	if path.Steps[0].GuideID != "Zebra" || path.Steps[1].GuideID != "Alpha" || path.Steps[2].GuideID != "Parent" {
		t.Fatalf("unexpected order: %v -> %v -> %v", path.Steps[0].GuideID, path.Steps[1].GuideID, path.Steps[2].GuideID)
	}
}

func TestFormatResolvedRangesAndHasResilientSelectors(t *testing.T) {
	if got := FormatResolvedRanges([][2]int{{10, 15}, {3, 3}}); got != "L3, L10-15" {
		t.Errorf("FormatResolvedRanges = %q, want %q", got, "L3, L10-15")
	}
	if HasResilientSelectors("1-5, 8") {
		t.Errorf("expected numeric-only segment to return false")
	}
	if !HasResilientSelectors("@foo") || !HasResilientSelectors("1-5, # Intro") {
		t.Errorf("expected resilient segment to return true")
	}
}
