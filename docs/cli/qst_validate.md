## qst validate

Validate the knowledge directory

### Synopsis

Validate is useful for checking if your knowledge directory correctly adheres to the formatting and structural constraints.

It also warns about names in practice questions, quizzes and curriculums that don't match any guide.
Warnings don't change the exit code, but a question, quiz or curriculum file that can't be read is an error.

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

