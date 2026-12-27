package cmd

import (
	"fmt"
	"strings"

	"github.com/Carter907/qst/internal/graph"
	"github.com/spf13/cobra"
)

var (
	linkInteractive bool
	linkDir         string
	linkSubguides   []string
	linkPrereqs     []string
	linkSegment     string
	linkPreview     bool
)

var linkCmd = &cobra.Command{
	Use:   "link [guide]",
	Short: "Link a subguide or prerequisite to an existing guide.",
	Long: `Link allows you to connect guides together in the knowledge graph.
- Use --subguide (or --sub, -s) to link one or more hierarchical subguides (with optional --segment).
  If a subguide is already linked, its segment will be updated in place. Without --segment, it keeps the one it has.
- Use --prereq to link one or more horizontal prerequisites of the exact same scope.
- Use both flags, or list several guides, to link them together. If any link is invalid, none are saved.
- Use --preview (-p) to preview numbered body lines for accurate segment range selection.
- Use --interactive (-i) for interactive guided selection with constraint checking.`,
	Example: `# Link a subguide by line number or heading
qst link "The Compilation Process" --subguide "Compiler" --segment 6
qst link "C Comments" --subguide "Comment" --segment "## C Comments"

# Link by marker, after putting <!-- @compiler --> and <!-- /@compiler --> around the text
qst link "The Compilation Process" --subguide "Compiler" --segment "@compiler"

# Link specifying file names or paths
qst link "The Compilation Process.md" --subguide "Compiler.md" --segment 6
qst link examples/C_programming/Scanf\ Function.md --prereq examples/C_programming/Variables\ and\ Assignment.md

# Link several subguides one at a time, so each has its own segment
qst link "Variables and Assignment" --subguide "Variable" --segment 4
qst link "Variables and Assignment" --subguide "Assignment" --segment 6

# Link a prerequisite of identical scope
qst link "Scanf Function" --prereq "Variables and Assignment"

# Link a prerequisite and a subguide together
qst link "Printf Function" --prereq "Variables and Assignment" --subguide "Printf" --segment 4

# Preview body lines before linking
qst link "Variables and Assignment" --preview

# Interactive link selection
qst link "Variables and Assignment" -i`,
	Args: cobra.ExactArgs(1),
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		dir := linkDir
		guideName := resolveGuideAndDir(cmd, args[0], &dir)

		res, err := loadGraphLenient(cmd, dir)
		if err != nil {
			return fmt.Errorf("Error parsing graph: %w", err)
		}
		guides := res.Guides

		currentGuide, err := lookupGuide(res, guideName)
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		config, err := graph.ParseConfig(dir)
		if err != nil {
			return fmt.Errorf("Failed to load manifest.yaml config: %w", err)
		}

		isPrereqSet := cmd.Flags().Changed("prereq")
		isSubguideSet := cmd.Flags().Changed("subguide") || cmd.Flags().Changed("sub")
		prereqs := append([]string(nil), linkPrereqs...)
		subguides := append([]string(nil), linkSubguides...)
		segment := linkSegment

		if linkPreview {
			cmd.Println("\n" + strings.Repeat("=", 80))
			cmd.Printf("Body Lines Preview: %s\n", guideName)
			cmd.Println(strings.Repeat("-", 80))
			bodyLines := strings.Split(currentGuide.Body, "\n")
			for i, line := range bodyLines {
				cmd.Printf("[L%3d] %s\n", i+1, line)
			}
			cmd.Println(strings.Repeat("-", 80))
			if !isPrereqSet && !isSubguideSet && !linkInteractive {
				return nil
			}
		}

		if linkInteractive || (!isPrereqSet && !isSubguideSet) {
			if err := promptLinkGuide(cmd, guideName, currentGuide, guides, config, &isPrereqSet, &isSubguideSet, &prereqs, &subguides, &segment); err != nil {
				return err
			}
		}

		if !isPrereqSet && !isSubguideSet {
			return fmt.Errorf("Error: must specify either --subguide or --prereq, or use -i for interactive mode.")
		}
		parsedPrereqs := parseGuideCSVOrSlice(prereqs)
		if isPrereqSet && len(parsedPrereqs) == 0 {
			return fmt.Errorf("Error: no prerequisite specified")
		}
		parsedSubguides := parseGuideCSVOrSlice(subguides)
		if isSubguideSet && len(parsedSubguides) == 0 {
			return fmt.Errorf("Error: no subguide specified")
		}

		// Check every link before writing any, each one against the graph with the earlier ones added.
		for _, prereq := range parsedPrereqs {
			if pe := res.ErrorForID(prereq); pe != nil {
				return fmt.Errorf("Error: %w", pe.Err)
			}
			if err := graph.ValidatePrerequisiteLink(guides, config, guideName, prereq); err != nil {
				return fmt.Errorf("Error: %w", err)
			}
			g := guides[guideName]
			g.Metadata.Prerequisites = append(g.Metadata.Prerequisites, prereq)
			guides[guideName] = g
		}
		var newSubguides []graph.SubGuideRelation
		for _, sub := range parsedSubguides {
			if pe := res.ErrorForID(sub); pe != nil {
				return fmt.Errorf("Error: %w", pe.Err)
			}
			relation := graph.SubGuideRelation{Guide: sub, Segment: segment}
			if segment == "" {
				// A blank segment is never valid, so don't replace a saved one with it.
				for _, s := range currentGuide.Metadata.SubGuides {
					if s.Guide == sub {
						relation.Segment = s.Segment
					}
				}
			}
			if err := graph.ValidateSubGuideLink(guides, config, guideName, sub, relation.Segment); err != nil {
				return fmt.Errorf("Error: %w", err)
			}
			newSubguides = append(newSubguides, relation)
			g := guides[guideName]
			g.Metadata.SubGuides = append(g.Metadata.SubGuides, relation)
			guides[guideName] = g
		}

		if err := graph.LinkGuides(currentGuide.Path, parsedPrereqs, newSubguides); err != nil {
			return fmt.Errorf("Failed to update guide: %w", err)
		}
		for _, prereq := range parsedPrereqs {
			cmd.Printf("Successfully linked prerequisite '%s' to '%s'\n", prereq, guideName)
		}
		for _, relation := range newSubguides {
			note := ""
			if segment == "" && relation.Segment != "" {
				note = fmt.Sprintf(" (kept segment '%s')", relation.Segment)
			}
			cmd.Printf("Successfully linked subguide '%s' to '%s'%s\n", relation.Guide, guideName, note)
		}
		return nil
	}),
}

func init() {
	linkCmd.Flags().BoolVarP(&linkInteractive, "interactive", "i", false, "Interactive mode with guided selection")
	linkCmd.Flags().StringVarP(&linkDir, "dir", "d", ".", "Knowledge graph directory")
	linkCmd.Flags().StringSliceVarP(&linkSubguides, "subguide", "s", nil, "Name(s) of the subguide(s) to link")
	linkCmd.Flags().StringSliceVar(&linkSubguides, "sub", nil, "Alias for --subguide")
	linkCmd.Flags().StringSliceVar(&linkPrereqs, "prereq", nil, "Name(s) of the prerequisite guide(s) to link")
	linkCmd.Flags().StringVar(&linkSegment, "segment", "", "Segment selector(s) in body: line ranges (4-8), headings (# Intro), or markers (@id)")
	linkCmd.Flags().BoolVarP(&linkPreview, "preview", "p", false, "Preview numbered body lines of the guide")

	rootCmd.AddCommand(linkCmd)
}
