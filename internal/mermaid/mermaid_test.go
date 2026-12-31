package mermaid

import (
	"strings"
	"testing"

	"github.com/Carter907/qst/engine/graph"
)

const styles = `
    classDef default fill:#ffffff,stroke:#1f2937,stroke-width:1.2px,rx:3px,ry:3px;
    classDef currentGuide fill:#f9fafb,stroke:#000000,stroke-width:2.5px,font-weight:bold;
`

func guideMap(guides ...graph.GuideDetailDTO) map[string]graph.GuideDetailDTO {
	byID := make(map[string]graph.GuideDetailDTO, len(guides))
	for _, g := range guides {
		byID[g.ID] = g
	}
	return byID
}

func TestGraph(t *testing.T) {
	got := Graph(guideMap(
		graph.GuideDetailDTO{
			ID:            "Loops",
			Prerequisites: []string{"Missing"},
			SubGuides:     []graph.SubGuideDTO{{Guide: `The "for" loop`}},
		},
		graph.GuideDetailDTO{ID: `The "for" loop`},
		graph.GuideDetailDTO{ID: "C"},
		graph.GuideDetailDTO{ID: "C++"},
	))
	want := "```mermaid\n" + `graph TD
    c["C"]
    c_2["C++"]
    loops["Loops"]
    the__for__loop["The #quot;for#quot; loop"]
    missing --> loops
    loops -.-> the__for__loop
` + "```"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestGuide(t *testing.T) {
	guides := guideMap(
		graph.GuideDetailDTO{
			ID:            "Parent",
			Scope:         "explanation",
			Body:          "<!-- @early -->\nEarly\n<!-- /@early -->\n## Late | \"Quoted\"\nLate",
			Prerequisites: []string{"Zebra", "Apple", "Zebra"},
			SubGuides: []graph.SubGuideDTO{
				{Guide: "Whole Two"},
				{Guide: "Late", Segment: `## Late | "Quoted"`},
				{Guide: "Whole One"},
				{Guide: "Early", Segment: "@early"},
				{Guide: "Not Found", Segment: "@nowhere"},
			},
		},
		graph.GuideDetailDTO{ID: "Zebra", Scope: "explanation", SubGuides: []graph.SubGuideDTO{{Guide: "Early"}}},
		graph.GuideDetailDTO{ID: "Apple", Scope: "explanation"},
		graph.GuideDetailDTO{ID: "Early", Scope: "definition"},
		graph.GuideDetailDTO{ID: "Late", Scope: "definition"},
		graph.GuideDetailDTO{ID: "User", Scope: "definition", Prerequisites: []string{"Early"}},
		graph.GuideDetailDTO{ID: "Alone"},
	)

	tests := []struct {
		name, guide, want string
	}{
		{
			name:  "links in frontmatter order, then in reading order",
			guide: "Parent",
			want: `graph LR
    zebra["Explanation<br/>Zebra"]
    apple["Explanation<br/>Apple"]
    parent["Explanation<br/>Parent"]
    early["Definition<br/>Early"]
    late["Definition<br/>Late"]
    whole_two["Whole Two"]
    whole_one["Whole One"]
    not_found["Not Found"]

    zebra --> parent
    apple --> parent
    parent -.->|"[@early]"| early
    parent -.->|"[## Late #124; #quot;Quoted#quot;]"| late
    parent -.-> whole_two
    parent -.-> whole_one
    parent -.->|"[@nowhere]"| not_found
` + styles + "    class parent currentGuide;\n",
		},
		{
			name:  "guides that link to one with no links",
			guide: "Early",
			want: `graph LR
    early["Definition<br/>Early"]
    user["Definition<br/>User"]
    parent["Explanation<br/>Parent"]
    zebra["Explanation<br/>Zebra"]

    early --> user
    parent -.-> early
    zebra -.-> early
` + styles + "    class early currentGuide;\n",
		},
		{
			name:  "nothing linked",
			guide: "Alone",
			want:  "graph LR\n    alone[\"Alone\"]\n\n" + styles + "    class alone currentGuide;\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Guide(tt.guide, guides, &graph.GraphDTO{})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if want := "```mermaid\n" + tt.want + "```"; got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}

	if _, err := Guide("Nobody", guides, &graph.GraphDTO{}); err == nil || !strings.Contains(err.Error(), "guide 'Nobody' not found") {
		t.Errorf("expected a not found error, got %v", err)
	}
}

func TestCleanID(t *testing.T) {
	for id, want := range map[string]string{
		"Simple":             "simple",
		"Names With Spaces":  "names_with_spaces",
		"11.1 Pointers":      "node_11_1_pointers",
		"Chapter-12: Arrays": "chapter_12__arrays",
		"???":                "node_",
	} {
		if got := cleanID(id); got != want {
			t.Errorf("cleanID(%q) = %q, want %q", id, got, want)
		}
	}
}

func TestNodeLabel(t *testing.T) {
	for _, tt := range []struct{ id, scope, want string }{
		{"Variable", "definition", "Definition<br/>Variable"},
		{"Automated CLI Markdown Documentation Generator", "", "Automated CLI Markdown<br/>Documentation Generator"},
		{"Testable Cobra Output Channels and Exit Interception", "", "Testable Cobra Output<br/>Channels and Exit<br/>Interception"},
		{`Guide with "quotes"`, "definition", "Definition<br/>Guide with #quot;quotes#quot;"},
	} {
		if got := nodeLabel(tt.id, tt.scope); got != tt.want {
			t.Errorf("nodeLabel(%q, %q) = %q, want %q", tt.id, tt.scope, got, tt.want)
		}
	}
}
