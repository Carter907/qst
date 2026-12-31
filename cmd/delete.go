package cmd

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Carter907/qst/engine/workspace"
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
Until you do, 'qst validate' reports the ones in items.yaml as errors and the ones in quizzes as warnings.
Use --with-questions to remove the ones in items.yaml and the guide's practice records too. Questions
inside a quiz always stay. If a file that would change can't be read, nothing is changed.

The guide is deleted even if that breaks a rule of the graph, such as a parent guide left without
subguides. These problems are listed.`,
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

		guides, err := loadReadable(cmd, dir)
		if err != nil {
			return fmt.Errorf("Error parsing graph: %w", err)
		}
		targetGuide, err := findGuide(guides, guideName)
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		preview, err := workspace.PreviewDeleteReferences(dir, guideName)
		if err != nil {
			return fmt.Errorf("Failed to delete guide '%s': %w", guideName, err)
		}
		study := findStudyRefs(dir, preview, deleteWithQuestions)

		if deleteDryRun {
			printDeletePreview(cmd, targetGuide.Path, preview, study)
			return nil
		}

		opts := workspace.DeleteGuideOptions{UnlinkReferences: true, ItemAction: "orphan", AllowNewErrors: true}
		if deleteWithQuestions {
			opts.ItemAction = "delete"
		}
		res, err := workspace.DeleteGuide(dir, guideName, opts)
		if err != nil {
			return fmt.Errorf("Failed to delete guide '%s': %w", guideName, err)
		}
		if !res.Saved {
			return fmt.Errorf("Failed to delete guide '%s': %w", guideName, issuesError(res.Validation.Issues))
		}

		cmd.Printf("Successfully deleted guide '%s' and pruned %d references.\n", guideName, study.pruned(preview))
		if study.questionsRemoved > 0 {
			cmd.Printf("Removed %d of its practice questions from items.yaml.\n", study.questionsRemoved)
		}
		if len(study.questionsKept) > 0 {
			cmd.Printf("Kept questions that still name '%s': %s\n", guideName, formatFileCounts(study.questionsKept))
			cmd.Println("To use them again, change their guide_id to another guide.")
			if study.keptInItems {
				cmd.Println("The graph won't pass 'qst validate' until the ones in items.yaml are moved to another guide or removed.")
			} else {
				cmd.Println("'qst validate' warns about them until they are moved to another guide or removed.")
			}
		}
		if len(preview.BlockingErrors) > 0 {
			cmd.Printf("Deleting it added problems to the graph (%d):\n", len(preview.BlockingErrors))
			printIssues(cmd, preview)
			cmd.Println("The graph won't pass 'qst validate' until they are fixed.")
		}
		return nil
	}),
}

func printDeletePreview(cmd *cobra.Command, path string, preview *workspace.ImpactPreviewDTO, study studyRefs) {
	cmd.Printf("Dry run: Would delete '%s' (%s)\n", preview.GuideID, path)
	total := study.pruned(preview)
	cmd.Printf("References to prune (%d total):\n", total)
	if refs := preview.ReferencingPrereqGuides; len(refs) > 0 {
		cmd.Printf("  • Prerequisites in %d guides: %s\n", len(refs), strings.Join(refs, ", "))
	}
	if refs := preview.ReferencingSubGuideParents; len(refs) > 0 {
		parents := make([]string, 0, len(refs))
		for _, ref := range refs {
			parents = append(parents, ref.ParentGuideID)
		}
		cmd.Printf("  • Subguides in %d guides: %s\n", len(parents), strings.Join(parents, ", "))
	}
	if refs := preview.ReferencingTours; len(refs) > 0 {
		cmd.Printf("  • Tours (%d): %s\n", len(refs), strings.Join(refs, ", "))
	}
	if len(study.lists) > 0 {
		cmd.Printf("  • Quizzes and curriculums: %s\n", formatFileCounts(study.lists))
	}
	if total == 0 {
		cmd.Println("  (No incoming references found)")
	}
	if study.questionsRemoved > 0 {
		cmd.Printf("Practice questions to remove from items.yaml: %d\n", study.questionsRemoved)
	}
	if len(study.questionsKept) > 0 {
		cmd.Printf("Questions to keep, which would still name the guide: %s\n", formatFileCounts(study.questionsKept))
		if study.keptInItems {
			cmd.Println("The graph wouldn't pass 'qst validate' until the ones in items.yaml are moved to another guide or removed.")
		} else {
			cmd.Println("'qst validate' would warn about them until they are moved to another guide or removed.")
		}
	}
	if len(preview.BlockingErrors) > 0 {
		cmd.Printf("Problems this would add to the graph (%d):\n", len(preview.BlockingErrors))
		printIssues(cmd, preview)
		cmd.Println("The graph wouldn't pass 'qst validate' until they are fixed.")
	}
}

func printIssues(cmd *cobra.Command, preview *workspace.ImpactPreviewDTO) {
	for _, issue := range preview.BlockingErrors {
		cmd.Printf("  • %s\n", issue.Message)
	}
}

// fileCount is a number of matches in a study file. The file is relative to the graph and uses "/".
type fileCount struct {
	file  string
	count int
}

// studyRefs is what deleting a guide does to the study files that name it.
type studyRefs struct {
	lists            []fileCount // entries removed from the guide lists of quizzes and curriculums
	questionsRemoved int         // questions removed from items.yaml
	questionsKept    []fileCount // questions that still name the guide
	keptInItems      bool        // some of them are in items.yaml
}

func findStudyRefs(dir string, preview *workspace.ImpactPreviewDTO, withQuestions bool) studyRefs {
	var refs studyRefs
	if withQuestions {
		refs.questionsRemoved = preview.QuizItemCount
	} else if preview.QuizItemCount > 0 {
		refs.questionsKept = append(refs.questionsKept, fileCount{"items.yaml", preview.QuizItemCount})
		refs.keptInItems = true
	}
	for _, quiz := range preview.QuizRefs {
		file := graphRelative(dir, quiz.FilePath)
		if quiz.Related {
			refs.lists = append(refs.lists, fileCount{file, 1})
		}
		if quiz.QuestionCount > 0 {
			refs.questionsKept = append(refs.questionsKept, fileCount{file, quiz.QuestionCount})
		}
	}
	units := make(map[string]int)
	for _, unit := range preview.CurriculumRefs {
		units[graphRelative(dir, unit.FilePath)]++
	}
	for _, file := range slices.Sorted(maps.Keys(units)) {
		refs.lists = append(refs.lists, fileCount{file, units[file]})
	}
	return refs
}

// pruned counts the references that deleting the guide removes. Questions aren't references.
func (r studyRefs) pruned(preview *workspace.ImpactPreviewDTO) int {
	total := len(preview.ReferencingPrereqGuides) + len(preview.ReferencingSubGuideParents) + len(preview.ReferencingTours)
	for _, c := range r.lists {
		total += c.count
	}
	return total
}

func graphRelative(dir, path string) string {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		rel = path
	}
	return filepath.ToSlash(rel)
}

// formatFileCounts lists files with a count each, such as "items.yaml (3), quizzes/one.yaml (1)".
func formatFileCounts(counts []fileCount) string {
	parts := make([]string, 0, len(counts))
	for _, c := range counts {
		parts = append(parts, fmt.Sprintf("%s (%d)", c.file, c.count))
	}
	return strings.Join(parts, ", ")
}

func init() {
	deleteCmd.Flags().StringVarP(&deleteDir, "dir", "d", ".", "Knowledge graph directory")
	deleteCmd.Flags().BoolVar(&deleteDryRun, "dry-run", false, "Preview references that would be pruned without deleting")
	deleteCmd.Flags().BoolVar(&deleteWithQuestions, "with-questions", false, "Also remove the guide's practice questions from items.yaml")
	rootCmd.AddCommand(deleteCmd)
}
