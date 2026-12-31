package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/Carter907/qst/engine/graph"
	"github.com/spf13/cobra"
)

var (
	formatDir         string
	formatScope       string
	formatTags        []string
	formatDryRun      bool
	formatInteractive bool
)

var formatCmd = &cobra.Command{
	Use:   "format [paths...]",
	Short: "Prepend YAML frontmatter to unformatted Markdown files in a knowledge graph.",
	Long:  "Format recursively scans the knowledge graph (or specified files/subdirectories) and prepends valid YAML frontmatter to plain Markdown files while skipping files that already have frontmatter and ignored directories.",
	Example: `# Format all unformatted .md files in the current graph using the lowest scope
qst format

# Preview changes without modifying any files
qst format --dry-run

# Format specific subdirectories or files with an explicit scope and tags
qst format Objects/ Types/NaN.md --scope definition --tags "js,core"

# Interactively choose scope and tags for each unformatted file
qst format -i`,
	Args: cobra.ArbitraryArgs,
	Run: runWithExit(func(cmd *cobra.Command, args []string) error {
		graphDir := resolveFormatGraphDir(cmd, args)

		config, err := graph.LoadManifest(graphDir)
		if err != nil {
			return fmt.Errorf("Failed to load manifest.yaml config: %w", err)
		}

		defaultScope := formatScope
		if cmd.Flags().Changed("scope") && defaultScope != "" {
			if !slices.Contains(config.Scopes, defaultScope) {
				return fmt.Errorf("Error: invalid scope '%s'. Valid scopes are: %v", defaultScope, config.Scopes)
			}
		} else {
			if len(config.Scopes) == 0 {
				return fmt.Errorf("Error: manifest.yaml defines no scopes")
			}
			defaultScope = config.Scopes[0]
		}

		defaultTags := parseCSVOrSlice(formatTags)

		targets, err := collectFormatTargets(cmd, args, graphDir)
		if err != nil {
			return err
		}

		var formattedCount, skippedCount, errorCount int
		for _, filePath := range targets {
			displayPath := formatDisplayPath(graphDir, filePath)

			raw, readErr := os.ReadFile(filePath)
			if readErr != nil {
				cmd.Printf("  error         %s (%v)\n", displayPath, readErr)
				errorCount++
				continue
			}

			switch graph.DetectFrontmatter(raw) {
			case graph.FrontmatterValid:
				cmd.Printf("  skipped       %s (already has frontmatter)\n", displayPath)
				skippedCount++
				continue
			case graph.FrontmatterMalformed:
				cmd.Printf("  error         %s (unclosed frontmatter delimiter '---')\n", displayPath)
				errorCount++
				continue
			case graph.FrontmatterNone:
				fileScope := defaultScope
				fileTags := slices.Clone(defaultTags)

				if formatInteractive {
					skipped, promptErr := promptFormatGuide(cmd, displayPath, raw, config, &fileScope, &fileTags)
					if promptErr != nil {
						return promptErr
					}
					if skipped {
						cmd.Printf("  skipped       %s (skipped interactively)\n", displayPath)
						skippedCount++
						continue
					}
				}

				if formatDryRun {
					cmd.Printf("  would format  %s (scope: %s)\n", displayPath, fileScope)
					formattedCount++
					continue
				}

				meta := graph.GuideMetadata{
					Scope: fileScope,
					Tags:  fileTags,
				}
				if writeErr := graph.PrependFrontmatter(graphDir, filePath, meta); writeErr != nil {
					cmd.Printf("  error         %s (%v)\n", displayPath, writeErr)
					errorCount++
					continue
				}

				cmd.Printf("  formatted     %s (scope: %s)\n", displayPath, fileScope)
				formattedCount++
			}
		}

		if formatDryRun {
			cmd.Printf("\nSummary (dry-run): %d would format, %d skipped, %d error(s)\n", formattedCount, skippedCount, errorCount)
		} else {
			cmd.Printf("\nSummary: %d formatted, %d skipped, %d error(s)\n", formattedCount, skippedCount, errorCount)
		}

		if errorCount > 0 {
			return fmt.Errorf("Error: %d file(s) failed to format", errorCount)
		}
		return nil
	}),
}

// resolveFormatGraphDir determines the knowledge graph root directory containing manifest.yaml.
func resolveFormatGraphDir(cmd *cobra.Command, args []string) string {
	if cmd.Flags().Changed("dir") {
		return formatDir
	}
	if len(args) > 0 {
		startDir := args[0]
		if info, err := os.Stat(startDir); err != nil || !info.IsDir() {
			startDir = filepath.Dir(startDir)
		}
		if startDir == "" {
			startDir = "."
		}
		if root, ok := findGraphRoot(startDir); ok {
			return root
		}
	}
	if root, ok := findGraphRoot("."); ok {
		return root
	}
	return formatDir
}

// collectFormatTargets resolves positional file/directory arguments (or the graph/current directory
// when no positional arguments are given) into a deduplicated, sorted list of .md files.
// Files found in a directory are left out if the graph in graphDir wouldn't count them as guides.
func collectFormatTargets(cmd *cobra.Command, args []string, graphDir string) ([]string, error) {
	walk := func(dir string) ([]string, error) {
		files, err := graph.WalkMarkdownFiles(dir)
		return slices.DeleteFunc(files, func(f string) bool { return !isGuideFile(graphDir, f) }), err
	}

	if len(args) == 0 {
		targetDir := "."
		if cmd.Flags().Changed("dir") {
			targetDir = formatDir
		}
		return walk(targetDir)
	}

	seen := make(map[string]bool)
	var files []string

	addUnique := func(p string) error {
		abs, err := filepath.Abs(p)
		if err != nil {
			return err
		}
		if !seen[abs] {
			seen[abs] = true
			files = append(files, filepath.Clean(p))
		}
		return nil
	}

	for _, arg := range args {
		resolvedArg := arg
		if cmd.Flags().Changed("dir") && !filepath.IsAbs(arg) {
			candidate := filepath.Join(formatDir, arg)
			if _, err := os.Stat(candidate); err == nil {
				resolvedArg = candidate
			}
		}

		info, err := os.Stat(resolvedArg)
		if err != nil {
			return nil, fmt.Errorf("Error: target path '%s' does not exist: %w", arg, err)
		}
		if info.IsDir() {
			walked, walkErr := walk(resolvedArg)
			if walkErr != nil {
				return nil, fmt.Errorf("Error walking %s: %w", resolvedArg, walkErr)
			}
			for _, f := range walked {
				if err := addUnique(f); err != nil {
					return nil, err
				}
			}
		} else {
			if filepath.Ext(resolvedArg) != ".md" {
				return nil, fmt.Errorf("Error: target file '%s' is not a .md file", arg)
			}
			if err := addUnique(resolvedArg); err != nil {
				return nil, err
			}
		}
	}

	sort.Strings(files)
	return files, nil
}

func formatDisplayPath(graphDir, filePath string) string {
	rel, err := filepath.Rel(graphDir, filePath)
	if err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(filePath)
}

func init() {
	formatCmd.Flags().StringVarP(&formatDir, "dir", "d", ".", "Knowledge graph directory")
	formatCmd.Flags().StringVar(&formatScope, "scope", "", "Scope to assign to unformatted guides (defaults to lowest scope in manifest.yaml)")
	formatCmd.Flags().StringSliceVar(&formatTags, "tags", nil, "Default tags to add to formatted guides")
	formatCmd.Flags().BoolVar(&formatDryRun, "dry-run", false, "Preview which files would be formatted without modifying disk")
	formatCmd.Flags().BoolVarP(&formatInteractive, "interactive", "i", false, "Interactively choose scope and tags for each unformatted file")

	rootCmd.AddCommand(formatCmd)
}
