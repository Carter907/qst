## qst format

Prepend YAML frontmatter to unformatted Markdown files in a knowledge graph.

### Synopsis

Format recursively scans the knowledge graph (or specified files/subdirectories) and prepends valid YAML frontmatter to plain Markdown files while skipping files that already have frontmatter and ignored directories.

```
qst format [paths...] [flags]
```

### Examples

```
# Format all unformatted .md files in the current graph using the lowest scope
qst format

# Preview changes without modifying any files
qst format --dry-run

# Format specific subdirectories or files with an explicit scope and tags
qst format Objects/ Types/NaN.md --scope definition --tags "js,core"

# Interactively choose scope and tags for each unformatted file
qst format -i
```

### Options

```
  -d, --dir string     Knowledge graph directory (default ".")
      --dry-run        Preview which files would be formatted without modifying disk
  -h, --help           help for format
  -i, --interactive    Interactively choose scope and tags for each unformatted file
      --scope string   Scope to assign to unformatted guides (defaults to lowest scope in manifest.yaml)
      --tags strings   Default tags to add to formatted guides
```

### SEE ALSO

* [qst](qst.md)	 - Create, check and share knowledge graphs written in Markdown

