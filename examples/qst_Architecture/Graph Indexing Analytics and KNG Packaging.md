---
scope: component
prerequisites:
  - Structural Hierarchy and Acyclic Validation
sub_guides:
  - guide: Inverted Graph Index and Degree Metrics
    segment: 6-10
  - guide: Deflate Zip Packaging and Zip Slip Guard
    segment: 12-14
tags: [graph, index, analytics, archive, kng]
---

# Graph Indexing Analytics and KNG Packaging

Once a knowledge graph is parsed and validated, the engine provides two higher-level capabilities: structural graph indexing/analytics (`index.go`, `analytics.go`, and `stats.go` in `engine/graph`) and `.kng` archive packaging (`engine/archive`).

## Bidirectional Graph Indexing and Topology Analytics

Because frontmatter only encodes forward outgoing links, `BuildIndex` constructs an in-memory `GraphIndex` mapping every guide to its incoming `Dependents` (reverse prerequisites), `ParentGuides` (reverse sub-guides), and containing `Tours`. The analytics build on the same guide map:
* **`qst stats`**: Combines `ComputeStats` with `LongestPrerequisiteChain` and `MaxSubguideDepth` to report orphan guides, scope distributions, and critical prerequisite paths.
* **`qst view --guide`**: Uses `GraphIndex` in `internal/mermaid` to draw a guide's dependents and parent guides next to its own links, with $O(1)$ lookups.

## `.kng` Distribution Lifecycle

To distribute a knowledge graph as a single portable artifact, `qst form` first runs `workspace.Check` as a mandatory gate before calling `archive.Pack` to compress all manifests, guides, diagrams, images, and study files into a `.kng` Deflate zip bundle, then lists any other files it left out. When a learner runs `qst free`, `archive.Unpack` verifies every entry against Zip Slip traversal as it reconstructs the directory tree.
