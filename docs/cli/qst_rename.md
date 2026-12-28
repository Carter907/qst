## qst rename

Rename a guide and update all references to it

### Synopsis

Rename changes a guide's file name and updates every reference to it: prerequisites, subguides,
manifest tours, practice questions, quizzes and curriculums. If a question, quiz or curriculum file
can't be read, nothing is changed. Saved practice history isn't updated.

```
qst rename [old_name] [new_name] [flags]
```

### Examples

```
# Rename a guide in the graph
qst rename "Old Name" "New Name" -d my_graph/

# Rename specifying file names or paths
qst rename "Old Name.md" "New Name.md"
qst rename my_graph/Old\ Name.md "New Name"
```

### Options

```
  -d, --dir string   Knowledge graph directory (default ".")
  -h, --help         help for rename
```

### SEE ALSO

* [qst](qst.md)	 - Create, check and share knowledge graphs written in Markdown

