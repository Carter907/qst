# File Format

Knowledge graphs are archived into `.kng` files which are zip archives containing markdown files (`.md`) denoted as "Guides". These guides have a particular format that makes them ideal for housing and structuring knowledge in a Directed Acyclic Graph (DAG). Guides can be located at the root of the knowledge graph or organized cleanly into nested subdirectories (e.g. `subtopic/Guide.md`).

## Guide Files

A guide is any file whose name ends in `.md`, in lowercase, except:
- hidden files, and anything in a hidden folder. Their names start with `.`
- anything in a folder named `public`, `node_modules`, `assets` or `vendor`, at any depth
- anything in the top-level `quizzes/` and `curriculums/`, which hold [study files](#study-files)

Every tool that reads a graph should follow this rule. [`guide_files.json`](../engine/graph/testdata/guide_files.json) lists example paths, so that other tools can test against them.

## Guide Metadata

These guides require a YAML frontmatter that carries their metadata. When formatting these markdown files you should make sure all fields specified below are included.

> [!NOTE]
> When creating metadata about language itself, it's important to realize that we are rubbing up against philosophical and linguistic barriers. There is no universally accepted way of measuring "scope" in a piece of text. Therefore, defining these terms qualitatively gives us some breathing room for their inherent fuzziness.

### Properties

#### `prerequisites`

A list of required guides.

**Strict Rule:** Horizontal edges in the knowledge graph can *only* exist between guides of the exact identical `scope` (horizontal relationship).

#### `sub_guides`

An optional list of sub-guide relation objects.

> [!NOTE]
> These sub-guides must be exactly one scope level smaller than the current guide, unless `relaxed_subguides: true` is set in the `manifest.yaml` which allows any smaller scope.

Each object must contain:
- `guide`: The name of the sub-guide being referenced.
- `segment`: One or more comma-separated selectors identifying where in the current guide's body this sub-guide is covered. Three selector forms are supported and may be freely mixed:
  - **Line ranges**: Explicit 1-based line numbers or ranges (e.g., `"10-20, 25-30"` or `"4, 6"`). Ranges must end within the body; a final newline ends the last line and does not add another one.
  - **Heading selectors**: Markdown ATX headings matched by exact `#` level, case-insensitively (e.g., `"# Compilation, ## Linking"`). A heading selector spans from that heading line through all nested subheadings until the next heading of equal or higher level (or EOF). Duplicate headings at the same level fail validation as ambiguous.
  - **Inline body markers**: Local `@id` tags (e.g., `"@compiler"`) matching `<!-- @compiler -->` and `<!-- /@compiler -->` HTML comment lines in the guide body (ignoring fenced code blocks). A marker ID may be repeated for discontiguous spans, includes its opening and closing marker lines in the resolved range, must enclose non-empty content, and every marker in a guide body must be referenced by a `sub_guide`.

#### `scope`

How much content is covered in a guide; how many concepts or things were explained. Scope is qualitative:
- **definition**: Smallest scope (singular term). *Example: "Exponent"*
- **description**: Smaller scope, but slightly larger than a definition, focusing heavily on providing examples and comparisons. *Example: "Graphs of Exponential Function"*
- **explanation**: Medium guide that explicitly relies on multiple descriptions to explain a mechanic. *Example: "Real-valued Functions"*
- **lesson**: Largest content type that aggregates and teaches multiple explanations. *Example: "Understanding Graphing in Algebra"*

### Tags

Tags name the topics that a guide is about, so that readers can find other guides on the same topic. Write them in lowercase with hyphens between words, and reuse the graph's existing tags where they fit. `qst tag list` shows them all.

```yaml
tags: [functions, rates-of-change]
```

Leave out anything that isn't a topic of the guide:
- **The subject of the whole graph**, such as `calculus` in a calculus graph, because every guide would have it. The graph's title says it, and [`subjects`](#subjects) names the broader field.
- **Chapters and parts**, such as `chapter-1`. Use [tours](#tours) or curriculums, which also keep the order.
- **The kind of guide**, such as `definition` or `overview`. Use [`scope`](#scope) or the title.

These are recommendations. `qst validate` accepts any tag.

### Title

The title of a guide is defined by its file name (excluding the `.md` extension). Each title must be unique in the graph, even across folders, and titles can't differ only by case.

### Body Formatting & Rich Content

The body of a guide supports standard GitHub Flavored Markdown (GFM) as well as rich academic notation:
- **LaTeX Mathematics**: Inline formulas using `$formula$` and block display equations using `$$equation$$` (rendered via local KaTeX in static site builds).
- **Mermaid Diagrams**: Code blocks marked with ` ```mermaid ` are rendered as interactive vector diagrams in the static site generator.

## Knowledge Graph Metadata and Configuration

At the root of all knowledge graphs is a `manifest.yaml` file (or fallback `quest.yaml`), which includes all constraint configuration and metadata of the knowledge graph.

### Format Version

#### `format`

The version of this file format that the graph uses, as a whole number. A manifest without `format` is read as version 1.

| Version | Adds | First `qst` version | First `quest` version |
|---|---|---|---|
| `1` | The original format | Any | Any |
| `2` | `authors` and `license` | v0.1.0-rc5 | v0.1.0 |
| `3` | `sources` | v0.1.0-rc6 | v0.3.0 |
| `4` | `subjects` | v0.1.0 | v0.4.0 |

Use the lowest version that covers the fields in the manifest, so that older versions of `qst` can still open the graph. `qst new` starts at version 1. Using a field from a later version is a validation error.

`qst` refuses to open a graph with a higher version than it supports, and changes nothing in it. Update `qst` to open the graph.

The version goes up when an older `qst` would reject, misread or erase something in the graph. That includes every new manifest field, because saving a manifest drops the fields that `qst` doesn't know.

### Descriptive Properties

These properties describe the knowledge graph as a whole.

#### `title`

The name given to the entire knowledge graph.

#### `description`

A small description of whatever your knowledge graph seeks to explain.

#### `subjects`

An optional list of the fields that the graph as a whole belongs to, with the main one first. Requires `format: 4`. A graph can have up to three, and names can't be blank or repeated, even in a different case.

Name broad fields, like the shelves of a library. The title and description say the rest. Any name works, but these keep graphs together: `Arts`, `Business`, `Computer Science`, `Data and AI`, `Education`, `Engineering`, `Health`, `History`, `Languages`, `Law`, `Mathematics`, `Philosophy`, `Programming`, `Science` and `Social Science`.

```yaml
format: 4
title: Calculus Foundations
subjects: [Mathematics]
```

Sites made with `qst build` show them on the home page, under the description. Subjects become public when you share the graph or its site.

#### `authors`

An optional list of the people who made the graph, by name. Names can't be blank or repeated. Requires `format: 2`.

#### `license`

Optional. How others may reuse the graph. Requires `format: 2`.

These SPDX IDs, in upper or lower case, are shown by name with a link to the license: `CC0-1.0`, `CC-BY-4.0`, `CC-BY-SA-4.0`, `CC-BY-ND-4.0`, `CC-BY-NC-4.0`, `CC-BY-NC-SA-4.0` and `CC-BY-NC-ND-4.0`. Any other text, such as `All rights reserved`, is shown as written.

```yaml
format: 2
authors: [Ada Park, Ben Ruiz]
license: CC-BY-4.0
```

Sites made with `qst build` show both on the home page. They become public when you share the graph or its site.

#### `sources`

An optional list of the works the graph is based on: the ones used to choose its topics, set their order or check facts. Requires `format: 3`. Put further reading in the guides instead.

| Field | Contents |
|---|---|
| `title` | The name of the work. Required, and can't be repeated. |
| `by` | Who made it, as one line of text |
| `url` | A web address that starts with `http://` or `https://` |
| `note` | How the graph uses it |

```yaml
format: 3
sources:
  - title: A First Course in Limits, 2nd edition
    by: Ada Park and Ben Ruiz
    note: Sets the topics and their order.
  - title: Open Calculus Notes
    url: https://example.com/calculus
```

Sites made with `qst build` list them on the home page, after the guides. Sources become public when you share the graph or its site. For a private file, such as a PDF of a textbook, name the work and leave out where the file is.

### Categories

#### `scopes`

An ordered list defining the valid "sizes" or hierarchical levels of guides, ordered strictly from smallest to largest. This establishes the vertical layers of your graph.

### Constraints

#### `relaxed_subguides`

When false, subguides must be strictly one step down on the scope ladder (e.g., an explanation can only contain
      descriptions).
Otherwise if true, it allows skipping rungs on the ladder (e.g., a lesson can directly encompass a definition).

#### `require_subguides`

When enabled, any guide above the lowest scope level must define at least one sub-guide. It prevents authors from creating high-level, complex guides without breaking them down into smaller constituent concepts.

#### `strict_coverage`

When enabled, every single line of a guide's body text must be mapped to at least one sub-guide segment. It ensures that no text exists in the guide that isn't explicitly tied to a tracked concept.

### Tours

While the knowledge graph is an interconnected network, tours define curated, step-by-step reading sequences (e.g., "Beginner Track" or "Chapter 1 Walkthrough") for learners who need a linear trajectory.

When `qst` changes a tour, it rewrites only the `tours` list. Your other fields keep their comments and style, but comments inside the list, blank lines and fields that `qst` doesn't know are removed. A manifest that uses YAML anchors or merge keys may lose all its comments. Quest Studio removes comments whenever it saves a manifest.

## Study Files

A graph can also hold practice questions, quizzes and curriculums, which Quest uses. This format defines where they are and where they name guides. Quest defines everything else in them.

| Files | Contents | Where they name a guide |
|---|---|---|
| `items.yaml` | Practice questions | `guide_id` in each entry of `items` |
| `quizzes/**/*.yaml` | Quizzes | `related_guides`, and `guide_id` in each entry of `items` |
| `curriculums/**/*.yaml` | Curriculums | `guides` in each entry of `units`, as a name or as a mapping with an `id` |

Files in `quizzes/` and `curriculums/` can also end in `.yml`. Hidden files and folders are ignored.

A tool that renames a guide must update all of these places. A tool that deletes one must remove it from `related_guides` and `guides`, but can keep the questions. The graphs in [`engine/workspace/testdata/rename`](../engine/workspace/testdata/rename) show one before and after a rename, so that other tools can test against them.

A learner's practice history isn't part of the graph.
