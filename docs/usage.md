# Usage Guide: End-to-End Knowledge Graph Workflow

This guide covers the complete end-to-end lifecycle of managing a knowledge graph with `qst`, from initialization to publication.

---

## 1. Initializing a Knowledge Graph (`qst new`)

To start a new knowledge graph, use `qst new`:

```sh
qst new Calculus
cd Calculus
```

This creates a new project directory with a `manifest.yaml` configuration file. Add `--starter` to include a starter guide, `starter.md`.

### Manifest Configuration
The `manifest.yaml` file defines the rules and taxonomy of your knowledge graph. Here is one with the title, description and tours filled in. The other values are the ones `qst new` sets:

```yaml
format: 1
title: Calculus Knowledge Graph
description: A structured curriculum of single-variable and multivariable calculus.
scopes:
  - definition
  - description
  - explanation
  - lesson
relaxed_subguides: false
require_subguides: true
strict_coverage: false
tours:
  - name: Core Foundations
    guides:
      - Limits
      - Derivatives
```

- **`format`**: Version of the file format. `qst` refuses to open a graph that needs a newer version.
- **`authors`** and **`license`**: Optional credit, shown on the home page of the built site. They need `format: 2`. See [File Format](format.md#authors).
- **`sources`**: Optional list of the works the graph is based on, shown on the home page of the built site. It needs `format: 3`. See [File Format](format.md#sources).
- **`subjects`**: Optional list of up to three broad fields the graph belongs to, such as `Mathematics`, shown on the home page of the built site. It needs `format: 4`. See [File Format](format.md#subjects).
- **`scopes`**: Ordered list of conceptual depth levels, from smallest (`definition`) to largest (`lesson`).
- **`relaxed_subguides`**: When `false`, subguides must sit exactly one scope rung below their parent.
- **`require_subguides`**: When `true`, guides above the base scope must define at least one subguide.
- **`strict_coverage`**: When `true`, every line of a guide that has subguides must be covered by a subguide segment. Use `qst new --strict-coverage` to start with it on.
- **`tours`**: Curated, linear reading paths for learners following a sequential trajectory.

*(Note: `quest.yaml` is also supported as an alternate configuration filename. `qst` reads and updates it only if there is no `manifest.yaml`.)*

---

## 2. Adding and Organizing Guides (`qst add`)

Guides are individual Markdown files containing frontmatter and instructional content.

### Adding a New Guide
```sh
qst add "Limits" --scope definition --tags functions,approximation
```

This creates `Limits.md` with structured YAML frontmatter and placeholder text to replace with your own:

```markdown
---
prerequisites: []
sub_guides: []
scope: definition
tags:
    - functions
    - approximation
---

## Limits

This is a guide for Limits.
```

### Subdirectory Support
Guides can be organized into subdirectories for cleaner repository structures:
```
Calculus/
├── manifest.yaml
├── Limits.md
└── differential/
    ├── Derivatives.md
    └── Power Rule.md
```
`qst` parses directory trees recursively, ignoring hidden directories and any named `public`, `node_modules`, `vendor` or `assets`. Markdown files in the top-level `quizzes/` and `curriculums/` aren't guides either. See [File Format](format.md#guide-files) for the exact rule.

### Rich Content: Mathematics & Diagrams
Guides support standard GitHub Flavored Markdown (GFM) along with academic enhancements:
- **LaTeX Math**: Inline formulas using `$f'(x)$` and block equations using `$$\lim_{x \to 0} \frac{\sin x}{x} = 1$$`.
- **Mermaid Diagrams**: Fenced code blocks with ` ```mermaid ` are converted into interactive SVG diagrams in the static site compiler.

---

## 3. Managing Relationships (`qst link`, `qst unlink`, `qst rename`)

The strength of `qst` lies in its dual-axis relationship model:
- **Horizontal prerequisites**: Dependencies between guides of the *same* scope.
- **Vertical subguides**: Decomposition of a guide into constituent components of *smaller* scope.

### Linking Prerequisites
To make `Limits` a prerequisite for `Continuity`:
```sh
qst link "Continuity" --prereq "Limits"
```

### Linking Subguides
To declare that `Derivatives` encompasses `Power Rule`:
```sh
qst link "Derivatives" --subguide "Power Rule" --segment 12-25
```
- `--segment`: Where the parent guide discusses the subguide: line ranges (`12-25`), a heading (`"## Power Rule"`) or a marker (`@power-rule`). `qst validate` requires one for every subguide. To change it, link the same subguide again with a new `--segment`. If you leave `--segment` out, the subguide keeps the segment it has.

### Linking Several at Once
Pass both flags, or a comma-separated list, to link several guides together. If any link is invalid, `qst link` saves none of them. `qst unlink` also takes both flags, with one guide each.

### Interactive Linking
Run `qst link` with only a guide name to launch an interactive terminal prompt (powered by Huh) that guides you through selecting relationship types, guides, and segments:
```sh
qst link "Derivatives"
```

### Unlinking Relationships
Remove a prerequisite or subguide without manually editing YAML:
```sh
qst unlink "Continuity" --prereq "Limits"
qst unlink "Derivatives" --subguide "Power Rule"
```
You can also run `qst unlink <guide> -i` for an interactive removal selector.

### Renaming Guides
When you rename a concept, manual search-and-replace across a large knowledge graph is prone to broken references. `qst rename` renames the file and cascades the update through all prerequisites, subguides, manifest tours, practice questions, quizzes, and curriculums. Your notes, practice history and curriculum checkmarks from Quest move to the new name too:
```sh
qst rename "Limits" "Introduction to Limits"
```

### Deleting Guides
`qst delete` removes a guide and every reference to it from other guides, tours, quizzes, and curriculums. Use `--dry-run` to see them first:
```sh
qst delete "Limits" --dry-run
qst delete "Limits"
```
Practice questions about the guide are kept and listed, so that you can move them to another guide. Until you do, `qst validate` reports the ones in `items.yaml` as errors and the ones in quizzes as warnings. Add `--with-questions` to remove the ones in `items.yaml` and the guide's practice records too.

The guide is deleted even if that breaks one of the graph's rules, such as `require_subguides` for a parent guide that has no other subguides. `qst delete` lists these problems, also with `--dry-run`.

---

## 4. Browsing and Inspecting (`qst list`, `qst inspect`, `qst view`)

### Listing Guides
List all guides alphabetically:
```sh
qst list
```

Use `-l, --long` for an aligned tabular overview displaying scope, tags, and relationship counts:
```sh
qst list -l
```

### Inspecting Guide Details
View complete metadata, prerequisites, subguides, and line coverage for an individual guide:
```sh
qst inspect "Derivatives"
```
Add `-c, --coverage` to include a line-by-line coverage preview directly in the terminal output.

### Terminal Mermaid Visualization
Export the graph's structure as a Mermaid.js diagram directly to stdout:
```sh
qst view
```

---

## 5. Coverage Auditing (`qst coverage`)

To ensure parent guides faithfully explain their subguides, `qst` measures body line coverage:

```sh
qst coverage "Derivatives"
```

This outputs a line-by-line breakdown indicating which lines of the guide are mapped to which subguide segments, helping you eliminate dead text and ensure comprehensive explanations.

---

## 6. Validating Graph Integrity (`qst validate`)

Before publishing or sharing a graph, run `qst validate`:

```sh
qst validate
```

`qst validate` verifies:
1. **Acyclicity (DAG)**: Detects cycles and prints the exact loop chain (e.g., `Prerequisite cycle detected: A -> B -> C -> A`).
2. **Scope Hierarchy**: Ensures horizontal prerequisites share the same scope and vertical subguides descend in scope.
3. **Reference Integrity**: Verifies that all prerequisites and subguides reference existing files.
4. **Segments**: Checks that every subguide has a segment, that it matches the guide's text, and that segments don't overlap.
5. **Manifest Rules**: Applies `relaxed_subguides`, `require_subguides` and `strict_coverage`, and checks that the manifest has a title, that scopes and tours have distinct names, and that tours list existing guides.
6. **Names**: Checks that no two guides have the same name, even if the case differs, and that the names work on Windows.
7. **Study Files**: Checks `items.yaml`, quizzes and curriculums. A question about a guide that doesn't exist is an error in `items.yaml` and a warning in a quiz.
8. **Links**: Warns about the number of guides without links. `qst stats` lists their names.

If any error is found, `qst validate` outputs actionable diagnostic messages and exits with code 1 for CI/CD integration. Warnings don't change the exit code, because a curriculum can list guides you haven't written yet.

---

## 7. Analyzing Graph Health & Metrics (`qst stats`)

Get an architectural overview of your knowledge graph:

```sh
qst stats
```

The statistics dashboard reports:
- **Overview Metrics**: Total guides, total edges, horizontal prerequisites, and vertical subguides.
- **Orphaned Guides**: The names of guides with no prerequisites or subguides, that no other guide links to and that aren't in a tour.
- **Scope Distribution**: Breakdown of how many guides belong to each scope level.
- **Graph Depth**: The longest prerequisite chain in the graph (identifying conceptual bottlenecks).
- **Tour Coverage**: Percentage of guides integrated into guided tours.
- **Aggregate Line Coverage**: Percentage of all guide lines mapped to subguide segments.

---

## 8. Compiling the Static Site (`qst build`)

Compile your knowledge graph into a publication-ready, standalone HTML website:

```sh
qst build . --out ./public
```

The graph must pass `qst validate`, apart from its check of study files, which the site doesn't use. If it doesn't, `qst build` prints the errors, exits with code 1 and leaves the output folder unchanged. To preview a graph that isn't valid yet, use `qst serve`.

When you delete or rename a guide or image, the next build removes its old file from the output folder. Files you added there yourself, such as `CNAME`, are kept. To tell them apart, `qst build` lists what it created in `.qst-build.json` in the output folder, so keep that file between builds. A site built before `qst` kept this list may still hold old pages. The first build warns about HTML files it didn't create, and you can delete the ones you don't need.

### Static Site Features
- **Academic Typography**: Clean serif typography, booktabs-style tables, and hairline gutter line numbering matching academic publications.
- **Local KaTeX Math**: LaTeX equations (`$math$` and `$$math$$`) rendered locally without external CDN dependencies.
- **Interactive Knowledge Graph Diagram**:
  - Embedded Mermaid.js DAG overview organized by horizontal scope layers.
  - Interactive pan, zoom, reset, and fullscreen controls.
  - Clickable nodes that navigate directly to guide pages.
- **Collapsible Sidebar with Session Persistence**:
  - Organized into distinct Tours and Scopes sections with color-coded accent indicators.
  - Dropdowns start collapsed by default.
  - Smooth rotating SVG disclosure chevrons.
  - Remembers open/closed states across page navigation using `sessionStorage`.
- **References & Relations Appendix**: Every guide page ends with an appendix detailing immediate prerequisites, dependents, subguides, and parent guides.

---

## 9. Packaging & Distributing (`qst form`, `qst free`)

### Packaging (`qst form`)
When you are ready to distribute your knowledge graph, package it into a `.kng` file:

```sh
qst form -o ./Calculus.kng
```

`qst form` first runs the same checks as `qst validate`, and doesn't create a package if there are errors.

A `.kng` package is a zip archive holding the manifest, all markdown guides, diagrams, and images.

It also includes the study files that Quest uses: `items.yaml` and the YAML files in `quizzes/` and `curriculums/`. These can hold answers. Curriculum materials in hidden folders, such as `.materials/`, are left out.

`qst form` lists any other files it leaves out, such as PDFs, code files, and anything in folders named `assets` or `vendor`. Hidden files, `public/`, `node_modules/` and other `.kng` files are left out without being listed.

### Extracting (`qst free`)
To unpack a `.kng` package into an editable knowledge graph directory:

```sh
qst free ./Calculus.kng ./Calculus_Unpacked
```

Parent directories are safely created, Zip Slip directory traversals are strictly blocked, and every file in the package is restored.
