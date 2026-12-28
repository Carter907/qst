## qst link

Link a subguide or prerequisite to an existing guide.

### Synopsis

Link allows you to connect guides together in the knowledge graph.
- Use --subguide (or --sub, -s) to link one or more hierarchical subguides (with optional --segment).
  If a subguide is already linked, its segment will be updated in place. Without --segment, it keeps the one it has.
- Use --prereq to link one or more horizontal prerequisites of the exact same scope.
- Use both flags, or list several guides, to link them together. If any link is invalid, none are saved.
- Use --preview (-p) to preview numbered body lines for accurate segment range selection.
- Use --interactive (-i) for interactive guided selection with constraint checking.

```
qst link [guide] [flags]
```

### Examples

```
# Link a subguide by line number or heading
qst link "The Compilation Process" --subguide "Compiler" --segment 6
qst link "C Comments" --subguide "Comment" --segment "## C Comments"

# Link by marker, after putting <!-- @compiler --> and <!-- /@compiler --> around the text
qst link "The Compilation Process" --subguide "Compiler" --segment "@compiler"

# Link specifying file names or paths
qst link "The Compilation Process.md" --subguide "Compiler.md" --segment 6
qst link examples/C_programming/Scanf\ Function.md --prereq examples/C_programming/Variables\ and\ Assignment.md

# Link several subguides one at a time, so each has its own segment
qst link "Variables and Assignment" --subguide "Variable" --segment 4
qst link "Variables and Assignment" --subguide "Assignment" --segment 6

# Link a prerequisite of identical scope
qst link "Scanf Function" --prereq "Variables and Assignment"

# Link a prerequisite and a subguide together
qst link "Printf Function" --prereq "Variables and Assignment" --subguide "Printf" --segment 4

# Preview body lines before linking
qst link "Variables and Assignment" --preview

# Interactive link selection
qst link "Variables and Assignment" -i
```

### Options

```
  -d, --dir string         Knowledge graph directory (default ".")
  -h, --help               help for link
  -i, --interactive        Interactive mode with guided selection
      --prereq strings     Name(s) of the prerequisite guide(s) to link
  -p, --preview            Preview numbered body lines of the guide
      --segment string     Segment selector(s) in body: line ranges (4-8), headings (# Intro), or markers (@id)
      --sub strings        Alias for --subguide
  -s, --subguide strings   Name(s) of the subguide(s) to link
```

### SEE ALSO

* [qst](qst.md)	 - Create, check and share knowledge graphs written in Markdown

