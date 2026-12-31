package cmd

import (
	"fmt"
	"strings"

	"github.com/Carter907/qst/engine/workspace"
	"github.com/spf13/cobra"
)

var renameDir string

var renameCmd = &cobra.Command{
	Use:   "rename [old_name] [new_name]",
	Short: "Rename a guide and update all references to it",
	Long: `Rename changes a guide's file name and updates every reference to it: prerequisites, subguides,
manifest tours, practice questions, quizzes and curriculums. Your notes, practice history and curriculum
checkmarks for the guide move to the new name too. If one of these files can't be read, nothing is changed.`,
	Example: `# Rename a guide in the graph
qst rename "Old Name" "New Name" -d my_graph/

# Rename specifying file names or paths
qst rename "Old Name.md" "New Name.md"
qst rename my_graph/Old\ Name.md "New Name"`,
	Args: cobra.ExactArgs(2),
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		dir := renameDir
		oldName := resolveGuideAndDir(cmd, args[0], &dir)
		newName := cleanGuideName(args[1])

		guides, err := loadReadable(cmd, dir)
		if err != nil {
			return fmt.Errorf("Error parsing graph: %w", err)
		}
		if _, err := findGuide(guides, oldName); err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		preview, err := workspace.PreviewRenameGuide(dir, oldName, newName)
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}
		if !preview.CanProceed {
			return fmt.Errorf("Error: %w", issuesError(preview.BlockingErrors))
		}
		res, err := workspace.RenameGuide(dir, oldName, newName)
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}
		if !res.Saved {
			return fmt.Errorf("Error: %w", issuesError(res.Validation.Issues))
		}

		cmd.Printf("Successfully renamed '%s' to '%s' and updated %d references.\n", oldName, newName, renamedReferences(preview))
		var personal []string
		if n := preview.NoteCount; n > 0 {
			personal = append(personal, countOf(n, "note"))
		}
		if n := preview.PracticeRecordCount; n > 0 {
			personal = append(personal, countOf(n, "practice record"))
		}
		if len(personal) > 0 {
			cmd.Printf("Also updated %s.\n", strings.Join(personal, " and "))
		}
		return nil
	}),
}

// renamedReferences counts what a rename updates in the graph and its study files.
func renamedReferences(p *workspace.ImpactPreviewDTO) int {
	count := len(p.ReferencingPrereqGuides) + len(p.ReferencingSubGuideParents) + len(p.ReferencingTours) +
		p.QuizItemCount + len(p.CurriculumRefs)
	for _, quiz := range p.QuizRefs {
		count += quiz.QuestionCount
		if quiz.Related {
			count++
		}
	}
	return count
}

// countOf formats a number of things, such as "1 note" or "2 notes".
func countOf(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}

func init() {
	renameCmd.Flags().StringVarP(&renameDir, "dir", "d", ".", "Knowledge graph directory")
	rootCmd.AddCommand(renameCmd)
}
