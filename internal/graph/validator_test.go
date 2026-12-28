package graph

import (
	"strings"
	"testing"
)

func TestValidateGraph(t *testing.T) {
	mockConfig := Manifest{
		Scopes: []string{"definition", "description", "explanation", "lesson"},
	}
	tests := []struct {
		name    string
		guides  map[string]Guide
		wantErr bool
	}{
		{
			name: "valid single guide",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true, Metadata: GuideMetadata{
						Scope: "definition",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid scope",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true, Metadata: GuideMetadata{
						Scope: "invalid_scope",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "valid prerequisite",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true, Metadata: GuideMetadata{
						Scope:         "lesson",
						Prerequisites: []string{"guide2"},
					},
				},
				"guide2": {
					ID:         "guide2",
					HasContent: true, Metadata: GuideMetadata{
						Scope: "lesson",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "unknown prerequisite",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true, Metadata: GuideMetadata{
						Scope:         "lesson",
						Prerequisites: []string{"unknown_guide"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "mismatched prerequisite scope",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true, Metadata: GuideMetadata{
						Scope:         "lesson",
						Prerequisites: []string{"guide2"},
					},
				},
				"guide2": {
					ID:         "guide2",
					HasContent: true, Metadata: GuideMetadata{
						Scope: "definition",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "valid sub-guide",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true,
					LineCount:  10,
					Metadata: GuideMetadata{
						Scope:     "lesson",
						SubGuides: []SubGuideRelation{{Guide: "guide2", Segment: "1-10"}},
					},
				},
				"guide2": {
					ID:         "guide2",
					HasContent: true, Metadata: GuideMetadata{
						Scope: "explanation",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "unknown sub-guide",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true, Metadata: GuideMetadata{
						Scope:     "lesson",
						SubGuides: []SubGuideRelation{{Guide: "unknown_guide"}},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid sub-guide scope (jumping level without relaxed_subguides)",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true, Metadata: GuideMetadata{
						Scope:     "lesson", // 4
						SubGuides: []SubGuideRelation{{Guide: "guide2", Segment: "1-10"}},
					},
				},
				"guide2": {
					ID:         "guide2",
					HasContent: true, Metadata: GuideMetadata{
						Scope: "description", // 2 (differs by 2)
					},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid sub-guide scope (larger scope)",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true, Metadata: GuideMetadata{
						Scope:     "explanation",
						SubGuides: []SubGuideRelation{{Guide: "guide2", Segment: "1-10"}},
					},
				},
				"guide2": {
					ID:         "guide2",
					HasContent: true, Metadata: GuideMetadata{
						Scope: "lesson", // larger scope than Explanation
					},
				},
			},
			wantErr: true,
		},
		{
			name: "cyclic prerequisites",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true, Metadata: GuideMetadata{
						Scope:         "lesson",
						Prerequisites: []string{"guide2"},
					},
				},
				"guide2": {
					ID:         "guide2",
					HasContent: true, Metadata: GuideMetadata{
						Scope:         "lesson",
						Prerequisites: []string{"guide1"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "transitive cycle in prerequisites",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true, Metadata: GuideMetadata{
						Scope:         "lesson",
						Prerequisites: []string{"guide2"},
					},
				},
				"guide2": {
					ID:         "guide2",
					HasContent: true, Metadata: GuideMetadata{
						Scope:         "lesson",
						Prerequisites: []string{"guide3"},
					},
				},
				"guide3": {
					ID:         "guide3",
					HasContent: true, Metadata: GuideMetadata{
						Scope:         "lesson",
						Prerequisites: []string{"guide1"},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateGraph(tt.guides, mockConfig)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateGraph() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCheckAcyclic(t *testing.T) {
	tests := []struct {
		name        string
		guides      map[string]Guide
		wantErr     bool
		errContains string
	}{
		{
			name:    "empty graph",
			guides:  map[string]Guide{},
			wantErr: false,
		},
		{
			name: "single node without dependencies",
			guides: map[string]Guide{
				"a": {ID: "a"},
			},
			wantErr: false,
		},
		{
			name: "linear acyclic chain",
			guides: map[string]Guide{
				"a": {ID: "a", HasContent: true, Metadata: GuideMetadata{Prerequisites: []string{"b"}}},
				"b": {ID: "b", HasContent: true, Metadata: GuideMetadata{Prerequisites: []string{"c"}}},
				"c": {ID: "c"},
			},
			wantErr: false,
		},
		{
			name: "diamond acyclic graph",
			guides: map[string]Guide{
				"a": {ID: "a", HasContent: true, Metadata: GuideMetadata{Prerequisites: []string{"b", "c"}}},
				"b": {ID: "b", HasContent: true, Metadata: GuideMetadata{Prerequisites: []string{"d"}}},
				"c": {ID: "c", HasContent: true, Metadata: GuideMetadata{Prerequisites: []string{"d"}}},
				"d": {ID: "d"},
			},
			wantErr: false,
		},
		{
			name: "self-referential cycle",
			guides: map[string]Guide{
				"a": {ID: "a", HasContent: true, Metadata: GuideMetadata{Prerequisites: []string{"a"}}},
			},
			wantErr:     true,
			errContains: "cycle detected in graph: a -> a",
		},
		{
			name: "sub_guide cycle",
			guides: map[string]Guide{
				"a": {ID: "a", HasContent: true, Metadata: GuideMetadata{SubGuides: []SubGuideRelation{{Guide: "b"}}}},
				"b": {ID: "b", HasContent: true, Metadata: GuideMetadata{SubGuides: []SubGuideRelation{{Guide: "a"}}}},
			},
			wantErr:     true,
			errContains: "cycle detected in graph: a -> b -> a",
		},
		{
			name: "mixed prerequisites and sub_guides cycle",
			guides: map[string]Guide{
				"a": {ID: "a", HasContent: true, Metadata: GuideMetadata{Prerequisites: []string{"b"}}},
				"b": {ID: "b", HasContent: true, Metadata: GuideMetadata{SubGuides: []SubGuideRelation{{Guide: "c"}}}},
				"c": {ID: "c", HasContent: true, Metadata: GuideMetadata{Prerequisites: []string{"a"}}},
			},
			wantErr:     true,
			errContains: "cycle detected in graph: a -> b -> c -> a",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckAcyclic(tt.guides)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckAcyclic() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.errContains != "" && (err == nil || !strings.Contains(err.Error(), tt.errContains)) {
				t.Errorf("expected error containing %q, got %v", tt.errContains, err)
			}
		})
	}
}

func TestValidateGraphRelaxedSubguides(t *testing.T) {
	mockConfig := Manifest{
		Scopes: []string{"definition", "description", "explanation", "lesson"},

		RelaxedSubguides: true,
	}

	guides := map[string]Guide{
		"guide1": {
			ID:         "guide1",
			HasContent: true,
			LineCount:  10,
			Metadata: GuideMetadata{
				Scope:     "lesson", // 4
				SubGuides: []SubGuideRelation{{Guide: "guide2", Segment: "1-10"}},
			},
		},
		"guide2": {
			ID:         "guide2",
			HasContent: true, Metadata: GuideMetadata{
				Scope: "description", // 2 (differs by 2)
			},
		},
	}

	err := ValidateGraph(guides, mockConfig)
	if err != nil {
		t.Errorf("ValidateGraph() with relaxed_subguides=true returned error = %v, want no error", err)
	}
}

func TestValidateGraphStrictCoverage(t *testing.T) {
	mockConfig := Manifest{
		Scopes:         []string{"definition", "description", "explanation", "lesson"},
		StrictCoverage: true,
	}

	tests := []struct {
		name    string
		guides  map[string]Guide
		wantErr bool
	}{
		{
			name: "full coverage valid",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true,
					LineCount:  10,
					Metadata: GuideMetadata{
						Scope: "lesson",
						SubGuides: []SubGuideRelation{
							{Guide: "guide2", Segment: "1-5"},
							{Guide: "guide3", Segment: "6-10"},
						},
					},
				},
				"guide2": {ID: "guide2", HasContent: true, Metadata: GuideMetadata{Scope: "explanation"}},
				"guide3": {ID: "guide3", HasContent: true, Metadata: GuideMetadata{Scope: "explanation"}},
			},
			wantErr: false,
		},
		{
			name: "missing coverage at start",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true,
					LineCount:  10,
					Metadata: GuideMetadata{
						Scope: "lesson",
						SubGuides: []SubGuideRelation{
							{Guide: "guide2", Segment: "2-10"},
						},
					},
				},
				"guide2": {ID: "guide2", HasContent: true, Metadata: GuideMetadata{Scope: "explanation"}},
			},
			wantErr: true, // missing line 1
		},
		{
			name: "missing coverage in middle",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true,
					LineCount:  10,
					Metadata: GuideMetadata{
						Scope: "lesson",
						SubGuides: []SubGuideRelation{
							{Guide: "guide2", Segment: "1-4"},
							{Guide: "guide3", Segment: "6-10"},
						},
					},
				},
				"guide2": {ID: "guide2", HasContent: true, Metadata: GuideMetadata{Scope: "explanation"}},
				"guide3": {ID: "guide3", HasContent: true, Metadata: GuideMetadata{Scope: "explanation"}},
			},
			wantErr: true, // missing line 5
		},
		{
			name: "missing coverage at end",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true,
					LineCount:  10,
					Metadata: GuideMetadata{
						Scope: "lesson",
						SubGuides: []SubGuideRelation{
							{Guide: "guide2", Segment: "1-9"},
						},
					},
				},
				"guide2": {ID: "guide2", HasContent: true, Metadata: GuideMetadata{Scope: "explanation"}},
			},
			wantErr: true, // missing line 10
		},
		{
			name: "overlapping segments",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true,
					LineCount:  10,
					Metadata: GuideMetadata{
						Scope: "lesson",
						SubGuides: []SubGuideRelation{
							{Guide: "guide2", Segment: "1-5"},
							{Guide: "guide3", Segment: "5-10"},
						},
					},
				},
				"guide2": {ID: "guide2", HasContent: true, Metadata: GuideMetadata{Scope: "explanation"}},
				"guide3": {ID: "guide3", HasContent: true, Metadata: GuideMetadata{Scope: "explanation"}},
			},
			wantErr: true, // overlaps at 5
		},
		{
			name: "strict coverage with trailing blank line at EOF covered to content end",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true,
					LineCount:  9,
					Body:       "Line 1\nLine 2\nLine 3\nLine 4\nLine 5\nLine 6\nLine 7\nLine 8\nLine 9\n",
					Metadata: GuideMetadata{
						Scope: "lesson",
						SubGuides: []SubGuideRelation{
							{Guide: "guide2", Segment: "1-9"},
						},
					},
				},
				"guide2": {ID: "guide2", HasContent: true, Metadata: GuideMetadata{Scope: "explanation"}},
			},
			wantErr: false,
		},
		{
			name: "single-line segment shorthand",
			guides: map[string]Guide{
				"guide1": {
					ID:         "guide1",
					HasContent: true,
					LineCount:  2,
					Metadata: GuideMetadata{
						Scope: "lesson",
						SubGuides: []SubGuideRelation{
							{Guide: "guide2", Segment: "1"},
							{Guide: "guide3", Segment: "2"},
						},
					},
				},
				"guide2": {ID: "guide2", HasContent: true, Metadata: GuideMetadata{Scope: "explanation"}},
				"guide3": {ID: "guide3", HasContent: true, Metadata: GuideMetadata{Scope: "explanation"}},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateGraph(tt.guides, mockConfig)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateGraph() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseSegments(t *testing.T) {
	tests := []struct {
		input   string
		want    [][2]int
		wantErr bool
	}{
		{
			input:   "4",
			want:    [][2]int{{4, 4}},
			wantErr: false,
		},
		{
			input:   "4, 6",
			want:    [][2]int{{4, 4}, {6, 6}},
			wantErr: false,
		},
		{
			input:   "1-5, 6, 8-10",
			want:    [][2]int{{1, 5}, {6, 6}, {8, 10}},
			wantErr: false,
		},
		{
			input:   "0",
			want:    nil,
			wantErr: true,
		},
		{
			input:   "10-5",
			want:    nil,
			wantErr: true,
		},
		{
			input:   "invalid",
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		got, err := ParseSegments(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseSegments(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			continue
		}
		if !tt.wantErr {
			if len(got) != len(tt.want) {
				t.Errorf("ParseSegments(%q) len = %d, want %d", tt.input, len(got), len(tt.want))
				continue
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("ParseSegments(%q)[%d] = %v, want %v", tt.input, i, got[i], tt.want[i])
				}
			}
		}
	}
}

func TestValidateGraphSegmentBounds(t *testing.T) {
	config := Manifest{
		Scopes: []string{"definition", "description"},
	}
	// Four lines. The trailing newline ends line 4; it does not start a fifth line.
	body := "# Parent\n\n## Section\nText.\n"

	tests := []struct {
		name    string
		segment string
		wantErr bool
	}{
		{"range within body", "1-4", false},
		{"list with stray comma", "1-2, 3-4,", false},
		{"range ending on phantom line after final newline", "3-5", true},
		{"heading reaching end of body", "## Section", false},
		{"range ends past body", "3-99", true},
		{"range starts past body", "10-12", true},
		{"single line past body", "6", true},
		{"later range past body", "1-2, 8-9", true},
		{"line past body mixed with heading", "## Section, 20", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			guides := map[string]Guide{
				"Parent": {
					ID:         "Parent",
					HasContent: true,
					Body:       body,
					LineCount:  CountBodyLines(body),
					Metadata: GuideMetadata{
						Scope:     "description",
						SubGuides: []SubGuideRelation{{Guide: "Child", Segment: tt.segment}},
					},
				},
				"Child": {ID: "Child", HasContent: true, Metadata: GuideMetadata{Scope: "definition"}},
			}

			validateErr := ValidateGraph(guides, config)
			linkErr := ValidateSubGuideLink(guides, config, "Parent", "Child", tt.segment)
			for source, err := range map[string]error{"ValidateGraph": validateErr, "ValidateSubGuideLink": linkErr} {
				if !tt.wantErr && err != nil {
					t.Errorf("%s: unexpected error: %v", source, err)
				}
				if tt.wantErr && (err == nil || !strings.Contains(err.Error(), "exceeds parent guide body line count (4)")) {
					t.Errorf("%s: expected out-of-bounds error, got %v", source, err)
				}
			}
		})
	}
}

func TestValidateGraphBlankSegment(t *testing.T) {
	config := Manifest{
		Scopes: []string{"definition", "description"},
	}
	for _, segment := range []string{" ", ",", " , ,"} {
		t.Run(segment, func(t *testing.T) {
			guides := map[string]Guide{
				"Parent": {
					ID:         "Parent",
					HasContent: true,
					Body:       "Text.\n",
					LineCount:  1,
					Metadata: GuideMetadata{
						Scope:     "description",
						SubGuides: []SubGuideRelation{{Guide: "Child", Segment: segment}},
					},
				},
				"Child": {ID: "Child", HasContent: true, Metadata: GuideMetadata{Scope: "definition"}},
			}
			if err := ValidateGraph(guides, config); err == nil || !strings.Contains(err.Error(), "contains no selectors") {
				t.Errorf("ValidateGraph: expected blank segment error, got %v", err)
			}
			if err := ValidateSubGuideLink(guides, config, "Parent", "Child", segment); err == nil || !strings.Contains(err.Error(), "contains no selectors") {
				t.Errorf("ValidateSubGuideLink: expected blank segment error, got %v", err)
			}
		})
	}
}

func TestCountBodyLines(t *testing.T) {
	tests := map[string]int{
		"":           0,
		"\n":         1,
		"one":        1,
		"one\n":      1,
		"one\ntwo":   2,
		"one\ntwo\n": 2,
		"one\n\n":    2,
	}
	for body, want := range tests {
		if got := CountBodyLines(body); got != want {
			t.Errorf("CountBodyLines(%q) = %d, want %d", body, got, want)
		}
	}
}

func TestValidateGraphReportsTheSameErrorEveryTime(t *testing.T) {
	guides := make(map[string]Guide)
	for _, id := range []string{"D", "B", "A", "C", "E"} {
		guides[id] = Guide{ID: id, HasContent: true, Metadata: GuideMetadata{Scope: "unknown"}}
	}
	guides["A"] = Guide{ID: "A", HasContent: true, Metadata: GuideMetadata{Scope: "definition"}}

	want := "guide 'B' has invalid scope: 'unknown'"
	for range 100 {
		if err := ValidateGraph(guides, Manifest{Scopes: []string{"definition"}}); err == nil || err.Error() != want {
			t.Fatalf("got: %v, want: %s", err, want)
		}
	}
}

func TestValidateGraphRejectsNamesThatDifferByCase(t *testing.T) {
	tests := []struct {
		names []string
		want  string
	}{
		{[]string{"Limits", "limits"}, "guide names 'Limits' and 'limits' differ only by case: found in Limits.md and limits.md"},
		{[]string{"éclair", "Other", "Éclair"}, "guide names 'Éclair' and 'éclair' differ only by case"},
		{[]string{"Limits", "Limits 2", "Limit"}, ""},
	}
	for _, tt := range tests {
		guides := make(map[string]Guide)
		for _, name := range tt.names {
			guides[name] = Guide{ID: name, Path: name + ".md", HasContent: true, Metadata: GuideMetadata{Scope: "definition"}}
		}
		err := ValidateGraph(guides, Manifest{Scopes: []string{"definition"}})
		if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("%v: got %v, want %q", tt.names, err, tt.want)
		}
	}
}
