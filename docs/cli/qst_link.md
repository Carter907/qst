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
# Link a subguide with a resilient or line segment
qst link "The Compilation Process" --subguide "Compiler" --segment "@compiler"
qst link "The Compilation Process" --subguide "Compiler" --segment "## Compilation"
qst link "The Compilation Process" --subguide "Compiler" --segment 6-6

# Link specifying file names or paths
qst link "The Compilation Process.md" --subguide "Compiler.md"
qst link examples/C_programming/Scanf\ Function.md --prereq examples/C_programming/Printf\ Function.md

# Link multiple subguides at once
qst link "Chapter 13 Strings" --subguide "String Fundamentals, String IO"

# Link a prerequisite of identical scope
qst link "Scanf Function" --prereq "Printf Function"

# Link a prerequisite and a subguide together
qst link "Scanf Function" --prereq "Printf Function" --subguide "Scanf" --segment "## Scanf Function"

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

* [qst](qst.md)	 - A lossless compression and formatting tool for knowledge

