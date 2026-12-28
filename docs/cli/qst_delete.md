## qst delete

Delete a guide and cascade removal of all references to it

### Synopsis

Delete removes a guide file from the knowledge graph and automatically prunes
all incoming references to it from other guides' prerequisites, subguides, manifest tours, quizzes and curriculums.

Practice questions about the guide are kept and listed, so that you can move them to another guide.
Use --with-questions to remove the ones in items.yaml too. Questions inside a quiz always stay.
If a question, quiz or curriculum file can't be read, nothing is changed.

```
qst delete [guide] [flags]
```

### Examples

```
# Delete a guide and clean up all references across the graph
qst delete "Old Concept" -d my_graph/

# Delete specifying file name or path
qst delete "Old Concept.md" -d my_graph/
qst delete my_graph/Old\ Concept.md

# Preview which references would be pruned without deleting
qst delete "Old Concept" -d my_graph/ --dry-run

# Delete a guide and its practice questions
qst delete "Old Concept" -d my_graph/ --with-questions

# Using the rm alias
qst rm "Old Concept"
```

### Options

```
  -d, --dir string       Knowledge graph directory (default ".")
      --dry-run          Preview references that would be pruned without deleting
  -h, --help             help for delete
      --with-questions   Also remove the guide's practice questions from items.yaml
```

### SEE ALSO

* [qst](qst.md)	 - Create, check and share knowledge graphs written in Markdown

