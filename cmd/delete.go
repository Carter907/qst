package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Carter907/qst/internal/graph"
	"github.com/spf13/cobra"
)

var (
	deleteDir           string
	deleteDryRun        bool
	deleteWithQuestions bool
)

var deleteCmd = &cobra.Command{
	Use:     "delete [guide]",
	Aliases: []string{"rm"},
	Short:   "Delete a guide and cascade removal of all references to it",
	Long: `Delete removes a guide file from the knowledge graph and automatically prunes
all incoming references to it from other guides' prerequisites, subguides, manifest tours, quizzes and curriculums.

Practice questions about the guide are kept and listed, so that you can move them to another guide.
Use --with-questions to remove the ones in items.yaml too. Questions inside a quiz always stay.
If a question, quiz or curriculum file can't be read, nothing is changed.`,
	Example: `# Delete a guide and clean up all references across the graph
qst delete "Old Concept" -d my_graph/

# Delete specifying file name or path
qst delete "Old Concept.md" -d my_graph/
qst delete my_graph/Old\ Concept.md

# Preview which references would be pruned without deleting
qst delete "Old Concept" -d my_graph/ --dry-run

# Delete a guide and its practice questions
qst delete "Old Concept" -d my_graph/ --with-questions

# Using the rm alias
qst rm "Old Concept"`,
	Args: cobra.ExactArgs(1),
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		dir := deleteDir
		guideName := resolveGuideAndDir(cmd, args[0], &dir)

		res, err := loadGraphLenient(cmd, dir)
		if err != nil {
			return fmt.Errorf("Error parsing graph: %w", err)
		}
		guides := res.Guides

		targetGuide, err := lookupGuide(res, guideName)
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		if deleteDryRun {
			study, err := graph.FindStudyRefs(dir, guideName, deleteWithQuestions)
			if err != nil {
				return fmt.Errorf("Error: %w", err)
			}
			config, _ := graph.ParseConfig(dir)
			idx := graph.BuildIndex(guides, config)

			prereqRefs := append([]string(nil), idx.GetDependents(guideName)...)
			sort.Strings(prereqRefs)
			subRefs := append([]string(nil), idx.GetParentGuides(guideName)...)
			sort.Strings(subRefs)
			tourRefs := append([]string(nil), idx.GetTours(guideName)...)
			sort.Strings(tourRefs)

			totalRefs := len(prereqRefs) + len(subRefs) + len(tourRefs) + study.Pruned()
			cmd.Printf("Dry run: Would delete '%s' (%s)\n", guideName, targetGuide.Path)
			cmd.Printf("References to prune (%d total):\n", totalRefs)
			if len(prereqRefs) > 0 {
				cmd.Printf("  • Prerequisites in %d guides: %s\n", len(prereqRefs), strings.Join(prereqRefs, ", "))
			}
			if len(subRefs) > 0 {
				cmd.Printf("  • Subguides in %d guides: %s\n", len(subRefs), strings.Join(subRefs, ", "))
			}
			if len(tourRefs) > 0 {
				cmd.Printf("  • Tours (%d): %s\n", len(tourRefs), strings.Join(tourRefs, ", "))
			}
			if len(study.Lists) > 0 {
				cmd.Printf("  • Quizzes and curriculums: %s\n", formatFileCounts(study.Lists))
			}
			if totalRefs == 0 {
				cmd.Println("  (No incoming references found)")
			}
			if study.QuestionsRemoved > 0 {
				cmd.Printf("Practice questions to remove from items.yaml: %d\n", study.QuestionsRemoved)
			}
			if len(study.QuestionsKept) > 0 {
				cmd.Printf("Questions to keep, which would still name the guide: %s\n", formatFileCounts(study.QuestionsKept))
			}
			return nil
		}

		prunedCount, study, err := graph.DeleteGuide(dir, guideName, deleteWithQuestions)
		if err != nil {
			return fmt.Errorf("Failed to delete guide '%s': %w", guideName, err)
		}

		cmd.Printf("Successfully deleted guide '%s' and pruned %d references.\n", guideName, prunedCount)
		if study.QuestionsRemoved > 0 {
			cmd.Printf("Removed %d of its practice questions from items.yaml.\n", study.QuestionsRemoved)
		}
		if len(study.QuestionsKept) > 0 {
			cmd.Printf("Kept questions that still name '%s': %s\n", guideName, formatFileCounts(study.QuestionsKept))
			cmd.Println("To use them again, change their guide_id to another guide.")
		}
		return nil
	}),
}

// formatFileCounts lists files with a count each, such as "items.yaml (3), quizzes/one.yaml (1)".
func formatFileCounts(counts []graph.FileCount) string {
	parts := make([]string, 0, len(counts))
	for _, c := range counts {
		parts = append(parts, fmt.Sprintf("%s (%d)", c.File, c.Count))
	}
	return strings.Join(parts, ", ")
}

func init() {
	deleteCmd.Flags().StringVarP(&deleteDir, "dir", "d", ".", "Knowledge graph directory")
	deleteCmd.Flags().BoolVar(&deleteDryRun, "dry-run", false, "Preview references that would be pruned without deleting")
	deleteCmd.Flags().BoolVar(&deleteWithQuestions, "with-questions", false, "Also remove the guide's practice questions from items.yaml")
	rootCmd.AddCommand(deleteCmd)
}
