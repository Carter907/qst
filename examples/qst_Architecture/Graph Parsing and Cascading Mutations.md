---
scope: component
prerequisites: []
sub_guides:
  - guide: Guide and Manifest Data Models
    segment: 6-8
  - guide: Line-Preserving Frontmatter Parser
    segment: 10-16
tags: [graph, parser, mutations, refactoring]
---

# Graph Parsing and Cascading Mutations

The graph persistence layer in `engine/graph` and `engine/workspace` bridges in-memory domain representations with atomic, reference-safe filesystem operations.

## Directory Discovery and Model Hydration

When `LoadFull(dirPath)` walks a knowledge graph directory, it skips hidden directories (`.git`), generated or third-party folders (`public/`, `node_modules/`, `vendor/`), and `assets/`, hydrating each guide file into a `GuideDetailDTO` keyed by its filename stem (`ID`). If two guides in nested subdirectories share the same filename stem, even in different letter case, `Validate` reports a `duplicate_guide_id` error so graph references remain globally unambiguous. Commands that can work on a graph with problems use `LoadReadable`, which leaves out the guides it cannot read and says why.

## Reference-Safe Cascading Graph Mutations

Because guide relationships are stored distributedly across individual Markdown frontmatter blocks and `manifest.yaml` tours, the engine provides high-level operations that maintain referential integrity across the entire directory:

* **Edge & Tag Mutations (`LinkGuides`, `UnlinkGuides`, `AddTags`, `RemoveTags`)**: Check every change first, then rewrite the guide's frontmatter once, preserving original CRLF/LF line endings and body line numbers.
* **Cascading Guide Deletion (`workspace.DeleteGuide`)**: Prunes every incoming reference from other guides' `Prerequisites` and `SubGuides` and from every tour in `manifest.yaml`. It plans all the new file contents before the first write, so a file it cannot read leaves the graph unchanged.
* **Cascading Guide Rename (`workspace.RenameGuide`)**: Verifies the old ID exists and the new ID is valid and does not collide, rewrites every incoming prerequisite, sub-guide, tour, and study file reference to the new ID, and renames the underlying `.md` file via `os.Rename`.
