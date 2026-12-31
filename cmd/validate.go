package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Carter907/qst/engine/graph"
	"github.com/Carter907/qst/engine/workspace"
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate [directory]",
	Short: "Validate the knowledge directory",
	Long: `Validate is useful for checking if your knowledge directory correctly adheres to the formatting and structural constraints.

It also checks practice questions, quizzes and curriculums. A question in items.yaml about a guide that doesn't exist is an error, and one in a quiz is a warning.
Warnings don't change the exit code. They also include guides and quizzes that a curriculum names but that don't exist yet, and the number of guides without links.`,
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

		res, err := workspace.Check(dir)
		if err != nil {
			return fmt.Errorf("Error checking graph: %w", err)
		}
		if res.Valid {
			readable, err := graph.LoadReadable(dir)
			if err != nil {
				return fmt.Errorf("Error parsing graph: %w", err)
			}
			cmd.Printf("Knowledge graph parses and is valid with %d guides in %s\n", len(readable.Guides), dir)
		}
		printWarnings(cmd, res)
		return validationError(res)
	}),
}

// printWarnings prints the warnings of a check. Guides without links get a single line, because there can be many.
func printWarnings(cmd *cobra.Command, res *graph.ValidationResultDTO) {
	unlinked := 0
	for _, issue := range res.Issues {
		if issue.Code == "orphan_guide" {
			unlinked++
		} else if issue.Severity == "warning" {
			cmd.Printf("warning: %s\n", issue.Message)
		}
	}
	switch unlinked {
	case 0:
	case 1:
		cmd.Println("warning: 1 guide has no links; run 'qst stats' to see its name")
	default:
		cmd.Printf("warning: %d guides have no links; run 'qst stats' to see their names\n", unlinked)
	}
}

// validationError returns an error that lists every error of a check, or nil if there are none.
func validationError(res *graph.ValidationResultDTO) error {
	if res.Valid {
		return nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Validation failed with %d error(s):", res.ErrorCount)
	for _, issue := range res.Issues {
		if issue.Severity == "error" {
			fmt.Fprintf(&b, "\nerror: %s", issue.Message)
		}
	}
	return errors.New(b.String())
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
