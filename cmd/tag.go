package cmd

import (
	"fmt"
	"sort"

	"github.com/Carter907/qst/engine/graph"
	"github.com/spf13/cobra"
)

var tagDir string

var tagCmd = &cobra.Command{
	Use:   "tag",
	Short: "Manage taxonomy tags on guides in the knowledge graph",
	Long:  "Tag provides commands to list, add, and remove tags from guides' frontmatter.",
}

var tagListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tags used across the knowledge graph",
	Example: `# List all tags in the graph
qst tag list

# List tags in a specific directory
qst tag list -d examples/C_programming`,
	Args: cobra.NoArgs,
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		res, err := loadReadable(cmd, tagDir)
		if err != nil {
			return fmt.Errorf("Error parsing graph: %w", err)
		}

		tagCounts := make(map[string]int)
		for _, g := range res.Guides {
			for _, t := range g.Tags {
				tagCounts[t]++
			}
		}

		if len(tagCounts) == 0 {
			cmd.Println("No tags found across the knowledge graph.")
			return nil
		}

		var tags []string
		for t := range tagCounts {
			tags = append(tags, t)
		}
		sort.Strings(tags)

		cmd.Printf("Tags (%d):\n", len(tags))
		for _, t := range tags {
			cmd.Printf("  • %-20s (%d guides)\n", t, tagCounts[t])
		}
		return nil
	}),
}

var tagAddCmd = &cobra.Command{
	Use:   "add [guide] [tag...]",
	Short: "Add one or more tags to a guide",
	Example: `# Add tags to a guide
qst tag add "Printf Function" "io" "c-standard" -d examples/C_programming

# Add tags specifying file name or path
qst tag add "Printf Function.md" "io" -d examples/C_programming
qst tag add examples/C_programming/Printf\ Function.md "io"`,
	Args: cobra.MinimumNArgs(2),
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		dir := tagDir
		guideName := resolveGuideAndDir(cmd, args[0], &dir)
		tags := args[1:]

		res, err := loadReadable(cmd, dir)
		if err != nil {
			return fmt.Errorf("Error parsing graph: %w", err)
		}

		if _, err := findGuide(res, guideName); err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		tagList := parseCSVOrSlice(tags)
		if err := graph.AddTags(dir, guideName, tagList); err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		cmd.Printf("Successfully added %d tag(s) to '%s'\n", len(tagList), guideName)
		return nil
	}),
}

var tagRemoveCmd = &cobra.Command{
	Use:   "remove [guide] [tag...]",
	Short: "Remove one or more tags from a guide",
	Example: `# Remove a tag from a guide
qst tag remove "Printf Function" "io" -d examples/C_programming

# Remove a tag specifying file name or path
qst tag remove "Printf Function.md" "io" -d examples/C_programming
qst tag remove examples/C_programming/Printf\ Function.md "io"`,
	Args: cobra.MinimumNArgs(2),
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		dir := tagDir
		guideName := resolveGuideAndDir(cmd, args[0], &dir)
		tags := args[1:]

		res, err := loadReadable(cmd, dir)
		if err != nil {
			return fmt.Errorf("Error parsing graph: %w", err)
		}

		if _, err := findGuide(res, guideName); err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		tagList := parseCSVOrSlice(tags)
		if err := graph.RemoveTags(dir, guideName, tagList); err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		cmd.Printf("Successfully removed %d tag(s) from '%s'\n", len(tagList), guideName)
		return nil
	}),
}

func init() {
	tagCmd.PersistentFlags().StringVarP(&tagDir, "dir", "d", ".", "Knowledge graph directory")

	tagCmd.AddCommand(tagListCmd)
	tagCmd.AddCommand(tagAddCmd)
	tagCmd.AddCommand(tagRemoveCmd)

	rootCmd.AddCommand(tagCmd)
}
