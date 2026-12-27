package cmd

import (
	"fmt"

	"github.com/Carter907/qst/internal/graph"
	"github.com/spf13/cobra"
)

var (
	unlinkInteractive bool
	unlinkDir         string
	unlinkSubguide    string
	unlinkPrereq      string
)

var unlinkCmd = &cobra.Command{
	Use:   "unlink [guide]",
	Short: "Unlink a subguide or prerequisite from an existing guide.",
	Long: `Unlink allows you to sever relationships between guides in the knowledge graph.
- Use --subguide (or --sub, -s) to remove a subguide relation.
- Use --prereq to remove a prerequisite relation.
- Use both flags to remove both. If either isn't linked, nothing is removed.
- Use --interactive (-i) to choose one existing link to remove.`,
	Example: `# Unlink a subguide
qst unlink "The Compilation Process" --subguide "Compiler"

# Unlink specifying file names or paths
qst unlink "The Compilation Process.md" --subguide "Compiler.md"
qst unlink examples/C_programming/Scanf\ Function.md --prereq examples/C_programming/Printf\ Function.md

# Unlink a prerequisite
qst unlink "Scanf Function" --prereq "Printf Function"

# Interactive link removal
qst unlink "Variables and Assignment" -i`,
	Args: cobra.ExactArgs(1),
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		dir := unlinkDir
		guideName := resolveGuideAndDir(cmd, args[0], &dir)
		prereq := cleanGuideName(unlinkPrereq)
		subguide := cleanGuideName(unlinkSubguide)

		currentGuide, _, err := resolveGuide(cmd, dir, guideName)
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		isPrereqSet := cmd.Flags().Changed("prereq")
		isSubguideSet := cmd.Flags().Changed("subguide") || cmd.Flags().Changed("sub")

		if unlinkInteractive || (!isPrereqSet && !isSubguideSet) {
			// The choice replaces the flags, so that only the link you pick is removed.
			prereq, subguide, err = promptUnlinkGuide(cmd, guideName, currentGuide)
			if err != nil || (prereq == "" && subguide == "") {
				return err
			}
		} else if isPrereqSet && prereq == "" {
			return fmt.Errorf("Error: no prerequisite specified")
		} else if isSubguideSet && subguide == "" {
			return fmt.Errorf("Error: no subguide specified")
		}

		var prereqs, subguides []string
		if prereq != "" {
			prereqs = append(prereqs, prereq)
		}
		if subguide != "" {
			subguides = append(subguides, subguide)
		}
		if err := graph.UnlinkGuides(currentGuide.Path, prereqs, subguides); err != nil {
			return fmt.Errorf("Error: %w", err)
		}
		if prereq != "" {
			cmd.Printf("Successfully unlinked prerequisite '%s' from '%s'\n", prereq, guideName)
		}
		if subguide != "" {
			cmd.Printf("Successfully unlinked subguide '%s' from '%s'\n", subguide, guideName)
		}
		return nil
	}),
}

func init() {
	unlinkCmd.Flags().BoolVarP(&unlinkInteractive, "interactive", "i", false, "Interactive mode with guided selection")
	unlinkCmd.Flags().StringVarP(&unlinkDir, "dir", "d", ".", "Knowledge graph directory")
	unlinkCmd.Flags().StringVarP(&unlinkSubguide, "subguide", "s", "", "Name of the subguide to unlink")
	unlinkCmd.Flags().StringVar(&unlinkSubguide, "sub", "", "Alias for --subguide")
	unlinkCmd.Flags().StringVar(&unlinkPrereq, "prereq", "", "Name of the prerequisite guide to unlink")

	rootCmd.AddCommand(unlinkCmd)
}
