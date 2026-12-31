package cmd

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Carter907/qst/engine/graph"
	"github.com/spf13/cobra"
)

var statsDir string

var statsCmd = &cobra.Command{
	Use:   "stats [directory]",
	Short: "Display statistics about the knowledge graph",
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		dir := statsDir
		if len(args) > 0 {
			dir = args[0]
		}

		config, err := graph.LoadManifest(dir)
		if err != nil {
			return fmt.Errorf("Error loading config: %w", err)
		}

		res, err := loadReadable(cmd, dir)
		if err != nil {
			return fmt.Errorf("Error parsing graph: %w", err)
		}
		guides := res.Guides

		totalGuides := len(guides)
		prereqEdges := 0
		subguideEdges := 0
		emptyGuides := 0
		scopeCounts := make(map[string]int)

		for _, guide := range guides {
			if strings.TrimSpace(guide.Body) == "" {
				emptyGuides++
			}
			scopeCounts[guide.Scope]++

			for _, p := range guide.Prerequisites {
				if _, exists := guides[p]; exists {
					prereqEdges++
				}
			}
			for _, s := range guide.SubGuides {
				if _, exists := guides[s.Guide]; exists {
					subguideEdges++
				}
			}
		}

		totalEdges := prereqEdges + subguideEdges
		unlinked := graph.ComputeStats(config, guides).OrphanGuideIDs

		title := config.Title
		if title == "" {
			title = dir
		}

		cmd.Printf("Graph Statistics: %s (%s)\n", title, dir)
		cmd.Println(strings.Repeat("=", 60))

		// 1. Overview
		cmd.Println("Overview:")
		cmd.Printf("  Total Guides:          %d\n", totalGuides)
		cmd.Printf("  Prerequisite Edges:    %d\n", prereqEdges)
		cmd.Printf("  Subguide Edges:        %d\n", subguideEdges)
		cmd.Printf("  Total Edges:           %d\n", totalEdges)
		cmd.Printf("  Empty Guides:          %d\n", emptyGuides)
		cmd.Printf("  Orphaned Guides:       %d\n", len(unlinked))
		for _, id := range unlinked {
			cmd.Printf("    • %s\n", id)
		}

		// 2. Scope Distribution
		cmd.Println("\nScope Distribution:")
		seenScopes := make(map[string]bool)
		for _, s := range config.Scopes {
			seenScopes[s] = true
			count := scopeCounts[s]
			pct := 0.0
			if totalGuides > 0 {
				pct = (float64(count) / float64(totalGuides)) * 100.0
			}
			cmd.Printf("  • %-18s %3d (%5.1f%%)\n", s+":", count, pct)
		}
		for _, s := range slices.Sorted(maps.Keys(scopeCounts)) {
			if !seenScopes[s] {
				count := scopeCounts[s]
				pct := 0.0
				if totalGuides > 0 {
					pct = (float64(count) / float64(totalGuides)) * 100.0
				}
				name := s
				if name == "" {
					name = "(unscoped)"
				}
				cmd.Printf("  • %-18s %3d (%5.1f%%)\n", name+":", count, pct)
			}
		}

		// 3. Graph Depth & Learning Paths
		longestChain := graph.LongestPrerequisiteChain(guides)
		subDepth := graph.MaxSubguideDepth(guides)

		cmd.Println("\nGraph Depth & Learning Paths:")
		prereqDepth := len(longestChain)
		if prereqDepth == 0 {
			cmd.Println("  Prerequisite Depth:    0 guides")
		} else {
			cmd.Printf("  Prerequisite Depth:    %d guides\n", prereqDepth)
			if prereqDepth <= 5 {
				cmd.Printf("  Longest Chain:         %s\n", strings.Join(longestChain, " -> "))
			} else {
				start := longestChain[0]
				mid := longestChain[1]
				pen := longestChain[len(longestChain)-2]
				end := longestChain[len(longestChain)-1]
				cmd.Printf("  Longest Chain:         %s -> %s -> ... -> %s -> %s\n", start, mid, pen, end)
			}
		}
		cmd.Printf("  Subguide Max Depth:    %d levels\n", subDepth)

		// 4. Tour Coverage
		tourGuides := make(map[string]bool)
		for _, tour := range config.Tours {
			for _, g := range tour.Guides {
				if _, exists := guides[g]; exists {
					tourGuides[g] = true
				}
			}
		}
		touredCount := len(tourGuides)
		untouredCount := totalGuides - touredCount
		tourPct := 0.0
		if totalGuides > 0 {
			tourPct = (float64(touredCount) / float64(totalGuides)) * 100.0
		}

		cmd.Println("\nTour Coverage:")
		cmd.Printf("  Total Tours:           %d\n", len(config.Tours))
		cmd.Printf("  Guides in Tours:       %d/%d (%5.1f%%)\n", touredCount, totalGuides, tourPct)
		cmd.Printf("  Untoured Guides:       %d\n", untouredCount)

		// 5. Content & Subguide Coverage
		totalBodyLines := 0
		totalCoveredLines := 0
		totalUnmappedLines := 0
		totalOverlappingLines := 0

		for _, guide := range guides {
			report, err := graph.AnalyzeGuideCoverage(guide, config)
			if err == nil && report.TotalBodyLines > 0 {
				totalBodyLines += report.TotalBodyLines
				totalCoveredLines += report.CoveredLines
				totalUnmappedLines += report.UnmappedLines
				totalOverlappingLines += report.OverlappingLines
			}
		}

		if totalBodyLines > 0 {
			covPct := (float64(totalCoveredLines) / float64(totalBodyLines)) * 100.0
			cmd.Println("\nContent & Subguide Coverage:")
			cmd.Printf("  Total Body Lines:      %d lines\n", totalBodyLines)
			cmd.Printf("  Mapped Lines:          %d (%5.1f%%)\n", totalCoveredLines, covPct)
			cmd.Printf("  Unmapped Lines:        %d\n", totalUnmappedLines)
			cmd.Printf("  Overlapping Lines:     %d\n", totalOverlappingLines)
		}
		return nil
	}),
}

func init() {
	statsCmd.Flags().StringVarP(&statsDir, "dir", "d", ".", "Knowledge graph directory")
	rootCmd.AddCommand(statsCmd)
}
