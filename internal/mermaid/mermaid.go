// Package mermaid draws a knowledge graph as Mermaid diagrams for qst view.
package mermaid

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"unicode"

	"github.com/Carter907/qst/engine/graph"
)

// labelWidth is about how many characters of a guide's name fit on one line of its node.
const labelWidth = 24

// Graph returns a diagram of every guide in a graph, as a Markdown code block.
func Graph(guides map[string]graph.GuideDetailDTO) string {
	ids := slices.Sorted(maps.Keys(guides))

	// Links can name guides that don't exist. They need a node ID too, but they don't get a label.
	all := slices.Clone(ids)
	for _, id := range ids {
		all = append(all, guides[id].Prerequisites...)
		for _, sub := range guides[id].SubGuides {
			all = append(all, sub.Guide)
		}
	}
	slices.Sort(all)
	nodes := nodeIDs(all)

	var sb strings.Builder
	sb.WriteString("```mermaid\ngraph TD\n")
	for _, id := range ids {
		fmt.Fprintf(&sb, "    %s[\"%s\"]\n", nodes[id], escapeQuotes(id))
	}
	for _, id := range ids {
		for _, prereq := range guides[id].Prerequisites {
			fmt.Fprintf(&sb, "    %s --> %s\n", nodes[prereq], nodes[id])
		}
		for _, sub := range guides[id].SubGuides {
			fmt.Fprintf(&sb, "    %s -.-> %s\n", nodes[id], nodes[sub.Guide])
		}
	}
	sb.WriteString("```")
	return sb.String()
}

// Guide returns a diagram of one guide and the guides it links to, as a Markdown code block. If it links to none,
// the diagram shows the guides that link to it instead.
func Guide(guideID string, guides map[string]graph.GuideDetailDTO, manifest *graph.GraphDTO) (string, error) {
	guide, exists := guides[guideID]
	if !exists {
		return "", fmt.Errorf("guide '%s' not found in graph", guideID)
	}

	subGuides := inReadingOrder(guide)
	var dependents, parents []string
	if len(guide.Prerequisites) == 0 && len(subGuides) == 0 {
		idx := graph.BuildIndex(guides, manifest)
		dependents = idx.GetDependents(guideID)
		parents = idx.GetParentGuides(guideID)
	}

	ids := append(slices.Clone(guide.Prerequisites), guideID)
	for _, sub := range subGuides {
		ids = append(ids, sub.Guide)
	}
	ids = append(ids, dependents...)
	ids = append(ids, parents...)
	nodes := nodeIDs(ids)

	var sb strings.Builder
	sb.WriteString("```mermaid\ngraph LR\n")

	labeled := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !labeled[id] {
			labeled[id] = true
			fmt.Fprintf(&sb, "    %s[\"%s\"]\n", nodes[id], nodeLabel(id, guides[id].Scope))
		}
	}
	sb.WriteString("\n")

	// Two guides get one arrow of each kind, even if the frontmatter repeats a link.
	drawn := make(map[string]bool)
	drawEdge := func(from, arrow, label, to string) {
		key := nodes[from] + arrow + nodes[to]
		if !drawn[key] {
			drawn[key] = true
			fmt.Fprintf(&sb, "    %s %s%s %s\n", nodes[from], arrow, label, nodes[to])
		}
	}
	for _, prereq := range guide.Prerequisites {
		drawEdge(prereq, "-->", "", guideID)
	}
	for _, sub := range subGuides {
		label := ""
		if sub.Segment != "" {
			label = fmt.Sprintf("|\"%s\"|", escapeEdgeLabel("["+sub.Segment+"]"))
		}
		drawEdge(guideID, "-.->", label, sub.Guide)
	}
	for _, dependent := range dependents {
		drawEdge(guideID, "-->", "", dependent)
	}
	for _, parent := range parents {
		drawEdge(parent, "-.->", "", guideID)
	}

	sb.WriteString("\n")
	sb.WriteString("    classDef default fill:#ffffff,stroke:#1f2937,stroke-width:1.2px,rx:3px,ry:3px;\n")
	sb.WriteString("    classDef currentGuide fill:#f9fafb,stroke:#000000,stroke-width:2.5px,font-weight:bold;\n")
	fmt.Fprintf(&sb, "    class %s currentGuide;\n", nodes[guideID])
	sb.WriteString("```")
	return sb.String(), nil
}

// inReadingOrder returns the sub-guides of a guide by the first line of their segment. Those without a segment that
// can be found come last, in the order of the frontmatter.
func inReadingOrder(guide graph.GuideDetailDTO) []graph.SubGuideDTO {
	firstLine := make(map[string]int, len(guide.SubGuides)) // segment -> line
	for _, sub := range guide.SubGuides {
		line := math.MaxInt
		if sub.Segment != "" {
			if ranges, err := guide.ResolveSegment(sub.Segment); err == nil {
				for _, r := range ranges {
					line = min(line, r.StartLine)
				}
			}
		}
		firstLine[sub.Segment] = line
	}

	sorted := slices.Clone(guide.SubGuides)
	slices.SortStableFunc(sorted, func(a, b graph.SubGuideDTO) int {
		return cmp.Compare(firstLine[a.Segment], firstLine[b.Segment])
	})
	return sorted
}

// nodeIDs gives each guide a different node ID that is safe to use in Mermaid. When two names would get the same one,
// the later guide gets a number.
func nodeIDs(guideIDs []string) map[string]string {
	nodes := make(map[string]string, len(guideIDs))
	used := make(map[string]bool, len(guideIDs))
	for _, id := range guideIDs {
		if _, done := nodes[id]; done {
			continue
		}
		base := cleanID(id)
		node := base
		for n := 2; used[node]; n++ {
			node = fmt.Sprintf("%s_%d", base, n)
		}
		used[node] = true
		nodes[id] = node
	}
	return nodes
}

func cleanID(id string) string {
	clean := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, strings.ToLower(id))
	clean = strings.Trim(clean, "_")
	if clean == "" || (clean[0] >= '0' && clean[0] <= '9') {
		return "node_" + clean
	}
	return clean
}

// nodeLabel returns the scope of a guide, if it has one, above its name.
func nodeLabel(id, scope string) string {
	name := escapeQuotes(wrap(id, labelWidth))
	if scope == "" {
		return name
	}
	r := []rune(escapeQuotes(scope))
	return string(unicode.ToUpper(r[0])) + string(r[1:]) + "<br/>" + name
}

// wrap breaks text between words into lines of at most width bytes. A longer word gets its own line.
func wrap(text string, width int) string {
	words := strings.Fields(text)
	if len(words) <= 1 {
		return text
	}
	lines := words[:1:1]
	for _, word := range words[1:] {
		last := &lines[len(lines)-1]
		if len(*last)+1+len(word) <= width {
			*last += " " + word
		} else {
			lines = append(lines, word)
		}
	}
	return strings.Join(lines, "<br/>")
}

func escapeQuotes(text string) string {
	return strings.ReplaceAll(text, "\"", "#quot;")
}

func escapeEdgeLabel(text string) string {
	return strings.NewReplacer("\"", "#quot;", "|", "#124;", "\r", " ", "\n", " ").Replace(text)
}
