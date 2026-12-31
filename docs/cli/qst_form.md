## qst form

zip a knowledge graph directory into the .kng archive file format

### Synopsis

Checks the knowledge graph, including its study files, and packages it into a compressed .kng archive.
The archive holds the manifest, guides, images, diagrams, practice questions, quizzes and curriculums.
Other files are left out and listed. Hidden files, public/, node_modules/ and other .kng files are left out without being listed.

```
qst form [directory] [flags]
```

### Examples

```
# From a directory
qst form my_knowledge

# From Current Directory
qst form

# Specify custom output path
qst form my_knowledge -o dist/bundle.kng
```

### Options

```
  -h, --help            help for form
  -o, --output string   Output path for the .kng archive (default: <directory-name>.kng)
```

### SEE ALSO

* [qst](qst.md)	 - Create, check and share knowledge graphs written in Markdown

