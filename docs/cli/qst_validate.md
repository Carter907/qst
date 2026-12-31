## qst validate

Validate the knowledge directory

### Synopsis

Validate is useful for checking if your knowledge directory correctly adheres to the formatting and structural constraints.

It also checks practice questions, quizzes and curriculums. A question in items.yaml about a guide that doesn't exist is an error, and one in a quiz is a warning.
Warnings don't change the exit code. They also include guides and quizzes that a curriculum names but that don't exist yet, and the number of guides without links.

```
qst validate [directory] [flags]
```

### Examples

```
# Validate Current Dir
qst validate

# Specify a Path
qst validate my_knowledge_graph_dir/
```

### Options

```
  -h, --help   help for validate
```

### SEE ALSO

* [qst](qst.md)	 - Create, check and share knowledge graphs written in Markdown

