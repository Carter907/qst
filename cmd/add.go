package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Carter907/qst/engine/graph"
	"github.com/spf13/cobra"
)

var (
	interactive      bool
	addDir           string
	addPrerequisites []string
	addScope         string
	addTags          []string
	addSubguides     []string
	addSegment       string
	addBody          string
	addFile          string
	addInPlace       bool
)

var addCmd = &cobra.Command{
	Use:   "add [name]",
	Short: "Add a new guide to the knowledge graph.",
	Long:  "Add allows you to insert a guide into the knowledge graph by specifying its prerequisites, subguides, and scope. A new markdown file will be inserted into the target directory.",
	Example: `# Add a new definition
qst add Exponent --scope definition

# Add a description and link its first subguide, specifying file names
qst add "String Operations.md" --scope description --subguide "String Length.md" --segment "## String Operations"

# Add to a specific directory with initial body content
qst add "Memory Layout" --dir my_graph/ --scope definition --body "How a program's memory is divided."`,
	Args: cobra.MaximumNArgs(1),
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		dir := addDir

		if addInPlace && (!cmd.Flags().Changed("file") || addFile == "") {
			return fmt.Errorf("Error: --in-place requires --file")
		}

		var name string
		var filename string

		if addInPlace {
			fileGuideName := resolveGuideAndDir(cmd, addFile, &dir)
			if len(args) == 1 {
				argName := cleanGuideName(args[0])
				if argName != fileGuideName {
					return fmt.Errorf("Error: guide name '%s' does not match --file '%s' when using --in-place", argName, addFile)
				}
			}
			name = fileGuideName
			filename = addFile
		} else {
			if len(args) == 0 {
				return fmt.Errorf("Error: guide name is required unless --in-place is used")
			}
			rawTarget := args[0]
			name = resolveGuideAndDir(cmd, rawTarget, &dir)

			filename = filepath.Join(dir, name+".md")
			if rawDir := filepath.Dir(rawTarget); rawDir != "." && rawDir != "" {
				if filepath.IsAbs(rawDir) || !cmd.Flags().Changed("dir") {
					filename = filepath.Join(rawDir, name+".md")
				} else {
					filename = filepath.Join(dir, rawDir, name+".md")
				}
			}

			if _, err := os.Stat(filename); !os.IsNotExist(err) {
				return fmt.Errorf("Error: %s already exists", filename)
			}
		}

		if !isGuideFile(dir, filename) {
			return fmt.Errorf("Error: %s can't be a guide, because the graph ignores hidden files and folders such as public, assets and quizzes", filename)
		}

		config, err := graph.LoadManifest(dir)
		if err != nil {
			return fmt.Errorf("Failed to load manifest.yaml config: %w", err)
		}
		if err := graph.CheckNewGuideName(dir, name, filename); err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		scope := addScope
		prereqs := parseGuideCSVOrSlice(addPrerequisites)
		subguides := parseGuideCSVOrSlice(addSubguides)
		tags := parseCSVOrSlice(addTags)
		segment := addSegment

		if interactive {
			if err := promptAddGuide(cmd, config, &scope, &prereqs, &tags); err != nil {
				return err
			}
		} else if !cmd.Flags().Changed("scope") || scope == "" {
			return fmt.Errorf("Error: --scope is required in non-interactive mode")
		}

		if !slices.Contains(config.Scopes, scope) {
			return fmt.Errorf("Error: invalid scope '%s'. Valid scopes are: %v", scope, config.Scopes)
		}

		var res *graph.ReadableGuides
		if len(prereqs) > 0 || len(subguides) > 0 {
			res, err = loadReadable(cmd, dir)
			if err != nil {
				return fmt.Errorf("Error parsing graph: %w", err)
			}
		}

		for _, prereq := range prereqs {
			if err := res.SkipReason(prereq); err != nil {
				return fmt.Errorf("Error: %w", err)
			}
			p, exists := res.Guides[prereq]
			if !exists {
				return fmt.Errorf("Error: prerequisite '%s' does not exist in graph", prereq)
			}
			if p.Scope != scope {
				return fmt.Errorf("Error: prerequisite '%s' has scope '%s', which does not match guide scope '%s'", prereq, p.Scope, scope)
			}
		}

		body := fmt.Sprintf("## %s\n\nThis is a guide for %s.\n", name, name)
		if cmd.Flags().Changed("file") && addFile != "" {
			fileBytes, readErr := os.ReadFile(addFile)
			if readErr != nil {
				return fmt.Errorf("Failed to read body file %s: %w", addFile, readErr)
			}
			if addInPlace {
				switch graph.DetectFrontmatter(fileBytes) {
				case graph.FrontmatterValid:
					return fmt.Errorf("Error: file already contains YAML frontmatter: %s", addFile)
				case graph.FrontmatterMalformed:
					return fmt.Errorf("Error: file starts with '---' but has no closing frontmatter delimiter: %s", addFile)
				}
			}
			body = string(fileBytes)
			if !strings.HasSuffix(body, "\n") {
				body += "\n"
			}
		} else if cmd.Flags().Changed("body") {
			body = addBody
			if !strings.HasSuffix(body, "\n") {
				body += "\n"
			}
		}

		var subRelations []graph.SubGuideDTO
		if len(subguides) > 0 {
			res.Guides[name] = graph.NewGuide(name, scope, body)

			for _, sub := range subguides {
				if err := res.SkipReason(sub); err != nil {
					return fmt.Errorf("Error: %w", err)
				}
				if valErr := graph.ValidateSubGuideLink(res.Guides, config, name, sub, segment); valErr != nil {
					return fmt.Errorf("Error: %w", valErr)
				}
				subRelations = append(subRelations, graph.SubGuideDTO{
					Guide:   sub,
					Segment: segment,
				})
			}
		}

		meta := graph.GuideMetadata{
			Prerequisites: prereqs,
			SubGuides:     subRelations,
			Scope:         scope,
			Tags:          tags,
		}

		if addInPlace {
			if err := graph.PrependFrontmatter(dir, filename, meta); err != nil {
				return fmt.Errorf("Failed to write %s: %w", filename, err)
			}
		} else {
			if err := graph.CreateGuideFile(dir, filename, meta, body); err != nil {
				return fmt.Errorf("Failed to write %s: %w", filename, err)
			}
		}

		cmd.Printf("Successfully added new guide: %s\n", filename)
		return nil
	}),
}

func init() {
	addCmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "Interactive mode")
	addCmd.Flags().StringVarP(&addDir, "dir", "d", ".", "Knowledge graph directory")
	addCmd.Flags().StringSliceVar(&addPrerequisites, "prerequisites", nil, "List of prerequisites")
	addCmd.Flags().StringVar(&addScope, "scope", "", "Scope of the guide (e.g. definition, description)")
	addCmd.Flags().StringSliceVar(&addTags, "tags", nil, "List of tags")
	addCmd.Flags().StringSliceVarP(&addSubguides, "subguide", "s", nil, "List of subguides to link")
	addCmd.Flags().StringSliceVar(&addSubguides, "sub", nil, "Alias for --subguide")
	addCmd.Flags().StringVar(&addSegment, "segment", "", "Segment selector(s) in body: line ranges (4-8), headings (# Intro), or markers (@id)")
	addCmd.Flags().StringVar(&addBody, "body", "", "Initial markdown body for the guide")
	addCmd.Flags().StringVar(&addFile, "file", "", "Path to file containing initial markdown body")
	addCmd.Flags().BoolVar(&addInPlace, "in-place", false, "Insert YAML frontmatter into the file passed to --file in place")

	rootCmd.AddCommand(addCmd)
}
