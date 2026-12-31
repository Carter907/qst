package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/Carter907/qst/engine/archive"
	"github.com/Carter907/qst/engine/graph"
	"github.com/Carter907/qst/engine/workspace"
	"github.com/spf13/cobra"
)

var formOutput string

// maxLeftOutShown limits how many left-out files form lists by name.
const maxLeftOutShown = 20

var formCmd = &cobra.Command{
	Use:   "form [directory]",
	Short: "zip a knowledge graph directory into the .kng archive file format",
	Long: `Checks the knowledge graph, including its study files, and packages it into a compressed .kng archive.
The archive holds the manifest, guides, images, diagrams, practice questions, quizzes and curriculums.
Other files are left out and listed. Hidden files, public/, node_modules/ and other .kng files are left out without being listed.`,
	Example: `# From a directory
qst form my_knowledge

# From Current Directory
qst form

# Specify custom output path
qst form my_knowledge -o dist/bundle.kng`,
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
		if err := validationError(res); err != nil {
			return err
		}
		readable, err := graph.LoadReadable(dir)
		if err != nil {
			return fmt.Errorf("Error parsing graph: %w", err)
		}

		absDir, err := filepath.Abs(dir)
		if err != nil {
			return fmt.Errorf("Error resolving path: %w", err)
		}

		outPath := formOutput
		if outPath == "" {
			baseName := filepath.Base(absDir)
			outPath = baseName + ".kng"
		}

		leftOut, err := archive.Pack(dir, outPath)
		if err != nil {
			return fmt.Errorf("Error archiving graph: %w", err)
		}

		cmd.Printf("Successfully packaged %d guides into %s\n", len(readable.Guides), outPath)
		if len(leftOut) > 0 {
			noun := "files that aren't"
			if len(leftOut) == 1 {
				noun = "file that isn't"
			}
			cmd.Printf("Left out %d %s part of the graph:\n", len(leftOut), noun)
			shown := leftOut[:min(len(leftOut), maxLeftOutShown)]
			for _, name := range shown {
				cmd.Printf("  %s\n", name)
			}
			if more := len(leftOut) - len(shown); more > 0 {
				cmd.Printf("  ...and %d more\n", more)
			}
		}
		return nil
	}),
}

func init() {
	formCmd.Flags().StringVarP(&formOutput, "output", "o", "", "Output path for the .kng archive (default: <directory-name>.kng)")
	rootCmd.AddCommand(formCmd)
}
