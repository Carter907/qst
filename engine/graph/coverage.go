package graph

import (
	"fmt"
	"strings"
)

// LineCoverage describes the coverage state of a single body line in a guide.
type LineCoverage struct {
	LineNumber int
	Text       string
	SubGuides  []string
	IsOverlap  bool
}

// GuideCoverageReport summarizes coverage information for a guide's body.
type GuideCoverageReport struct {
	GuideID          string
	Scope            string
	StrictCoverage   bool
	HasSubGuides     bool
	TotalBodyLines   int
	CoveredLines     int
	UnmappedLines    int
	OverlappingLines int
	Lines            []LineCoverage
}

// AnalyzeGuideCoverage reports which sub-guides cover each line of a guide's body.
func AnalyzeGuideCoverage(guide GuideDetailDTO, manifest *GraphDTO) (GuideCoverageReport, error) {
	report := GuideCoverageReport{
		GuideID:        guide.ID,
		Scope:          guide.Scope,
		StrictCoverage: manifest.StrictCoverage,
		HasSubGuides:   len(guide.SubGuides) > 0,
		TotalBodyLines: countBodyLines(guide.Body),
	}

	lineHits := make(map[int][]string)
	for _, sub := range guide.SubGuides {
		if sub.Segment == "" {
			continue
		}
		ranges, err := guide.ResolveSegment(sub.Segment)
		if err != nil {
			return report, fmt.Errorf("invalid segment '%s' for subguide '%s': %w", sub.Segment, sub.Guide, err)
		}
		for _, r := range ranges {
			// A range can end past the body, by any amount.
			for l := r.StartLine; l <= min(r.EndLine, report.TotalBodyLines); l++ {
				lineHits[l] = append(lineHits[l], sub.Guide)
			}
		}
	}

	report.Lines = make([]LineCoverage, report.TotalBodyLines)
	for i, text := range strings.Split(guide.Body, "\n")[:report.TotalBodyLines] {
		hits := lineHits[i+1]
		switch {
		case len(hits) == 0:
			report.UnmappedLines++
		case len(hits) > 1:
			report.OverlappingLines++
			report.CoveredLines++
		default:
			report.CoveredLines++
		}
		report.Lines[i] = LineCoverage{
			LineNumber: i + 1,
			Text:       text,
			SubGuides:  hits,
			IsOverlap:  len(hits) > 1,
		}
	}

	return report, nil
}
