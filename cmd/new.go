package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Carter907/qst/engine/graph"
	"github.com/spf13/cobra"
)

var (
	createStarter     bool
	newStrictCoverage bool
)

// starterGuide is the body of the guide that --starter adds.
const starterGuide = "## Starter Guide\n\nThis is an example guide. Replace this content with your own knowledge!\n"

// newCmd represents the new command
var newCmd = &cobra.Command{
	Use:   "new",
	Short: "create a new knowledge graph directory",
	Long:  "You start a new knowledge graph with the new command. You only have to specify the name of the knowledge graph; a directory will be created. If you don't specify a directory, the current directory will be used. You can optionally include a starter guide template.",
	Example: `# Specify New Directory
qst new learn-cpp

# Use Current Directory
qst new

# Create with starter guide
qst new --starter`,
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) != 0 {
			dir = args[0]
		}

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("Failed to create knowledge graph: %w", err)
		}

		if createStarter {
			starterPath := filepath.Join(dir, "starter.md")
			if _, err := os.Stat(starterPath); os.IsNotExist(err) {
				meta := graph.GuideMetadata{Scope: "definition", Tags: []string{"example"}}
				if err := graph.CreateGuideFile(dir, starterPath, meta, starterGuide); err != nil {
					return fmt.Errorf("Failed to create starter guide: %w", err)
				}
			} else {
				cmd.Println("Sample guide already exists, skipping write...")
			}
		}

		settings := graph.DefaultManifestInput("Your New Knowledge", "What can you say about this knowledge?")
		settings.StrictCoverage = newStrictCoverage
		manifest, created, err := graph.CreateManifest(dir, settings)
		if err != nil {
			return fmt.Errorf("Failed to write metafile: %w", err)
		}
		if !created {
			cmd.Printf("%s already exists, skipping write...\n", manifest)
		}
		cmd.Printf("Initialized knowledge graph in %s\n", dir)
		return nil
	}),
}

func init() {
	rootCmd.AddCommand(newCmd)
	newCmd.Flags().BoolVarP(&createStarter, "starter", "s", false, "Initialize with a starter markdown guide")
	newCmd.Flags().BoolVar(&newStrictCoverage, "strict-coverage", false, "Enable strict coverage mode in manifest.yaml")
}
