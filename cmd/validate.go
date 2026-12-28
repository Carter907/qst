package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/Carter907/qst/internal/graph"
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate [directory]",
	Short: "Validate the knowledge directory",
	Long: `Validate is useful for checking if your knowledge directory correctly adheres to the formatting and structural constraints.

It also warns about names in practice questions, quizzes and curriculums that don't match any guide.
Warnings don't change the exit code, but a question, quiz or curriculum file that can't be read is an error.`,
	Example: `# Validate Current Dir
qst validate

# Specify a Path
qst validate my_knowledge_graph_dir/`,
	Args: cobra.MaximumNArgs(1),
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}

		guides, err := loadValidGraph(dir)
		if err != nil {
			return err
		}

		if _, err := filepath.Abs(dir); err != nil {
			return fmt.Errorf("Error resolving path: %w", err)
		}

		missing, err := graph.FindMissingGuides(dir, guides)
		if err != nil {
			return fmt.Errorf("Validation failed:\n%w", err)
		}

		cmd.Printf("Knowledge graph parses and is valid with %d guides in %s\n", len(guides), dir)
		if len(missing) > 0 {
			subject := "names in study files don't"
			if len(missing) == 1 {
				subject = "name in study files doesn't"
			}
			cmd.Printf("Warning: %d %s match any guide:\n", len(missing), subject)
			for _, m := range missing {
				note := ""
				if m.InCurriculum() {
					note = " (shows as planned)"
				}
				cmd.Printf("  %s:%d: %q%s\n", m.File, m.Line, m.Name, note)
			}
		}
		return nil
	}),
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
