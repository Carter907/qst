---
scope: subsystem
prerequisites: []
sub_guides:
  - guide: Graph Parsing and Cascading Mutations
    segment: 6-8
  - guide: Structural Hierarchy and Acyclic Validation
    segment: 10-12
  - guide: Graph Indexing Analytics and KNG Packaging
    segment: 14-16
tags: [graph, subsystem, engine, dag]
---

# Knowledge Graph Core Engine

The `engine/` packages form the foundational domain subsystem of `qst`: `engine/graph` for the graph itself, `engine/workspace` for changes that span a whole folder, and `engine/archive` for `.kng` bundles. They are deliberately decoupled from terminal UI and HTML rendering so they can serve as a fast and deterministic graph library, for `qst` and for [Quest](https://github.com/Carter907/quest).

## 1. Line-Preserving Parsing and Cascading Persistence

At the persistence boundary (`graph.go`, `frontmatter.go`, `guide_edit.go`), `engine/graph` treats Markdown files on disk as the single source of truth. By deriving guide IDs from filenames, measuring `LineCount` strictly after the closing `---` frontmatter delimiter, and replacing only the bytes between the `---` delimiters, metadata edits (`LinkGuides`, `UnlinkGuides`, `AddTags`) never alter Markdown prose or shift body line numbers. `RenameGuide` and `DeleteGuide` in `engine/workspace` cascade reference updates across all guides, `manifest.yaml` tours, and study files.

## 2. Two-Dimensional DAG Validation and Pre-Flight Simulation

In `validate.go`, `ValidateSnapshot` enforces the structural grammar of a `qst` knowledge graph: horizontal `prerequisites` must share identical scopes (`prereq.Scope == guide.Scope`), vertical `sub_guides` must step down the scope hierarchy (`subScope < guideScope` with `relaxed_subguides` and `require_subguides` controls), `segment` line ranges must not overlap, and the horizontal and vertical graphs must each pass three-color DFS cycle detection (`detectCycles`). It returns every issue it finds instead of stopping at the first. Pre-flight simulation helpers (`ValidatePrerequisiteLink`, `ValidateSubGuideLink`) in `guide_edit.go` verify a new link's scopes, segment, and acyclicity in memory before CLI mutations touch the disk.

## 3. Inverted Indexing, DAG Analytics, and `.kng` Archiving

To support fast reverse queries and portable distribution, `BuildIndex` (`index.go`) constructs an in-memory `GraphIndex` of incoming `Dependents`, `ParentGuides`, and `Tours`, alongside memoized path analytics (`LongestPrerequisiteChain`, `MaxSubguideDepth` in `analytics.go`). Finally, `Pack` and `Unpack` (`engine/archive`) package and extract `.kng` Deflate zip bundles with cross-platform path normalization and Zip Slip directory traversal protection.
