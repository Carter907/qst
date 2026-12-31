---
scope: component
prerequisites:
  - Graph Parsing and Cascading Mutations
sub_guides:
  - guide: Three-Color DFS Cycle Detection
    segment: 6-12
  - guide: Segment Range Parser and Overlap Detector
    segment: 14-18
tags: [graph, validator, hierarchy, dag]
---

# Structural Hierarchy and Acyclic Validation

In `engine/graph/validate.go`, `Validate(dirPath)` reads a graph from disk and `ValidateSnapshot` enforces the mathematical and pedagogical invariants that distinguish a `qst` knowledge graph from an unstructured folder of Markdown notes. It returns every issue it finds, as errors and warnings with a code, a guide, and a line.

## Two-Dimensional Scope Invariants and Cycle Prevention

Every edge in a `qst` knowledge graph is validated against its scope's index in the manifest's `Scopes`, and `detectCycles` verifies that the prerequisite links and the sub-guide links are each acyclic:

1. **Horizontal Scope Equality**: A prerequisite must belong to the *exact same scope* as the dependent guide. Horizontal links represent sequential progression at the same level of abstraction.
2. **Vertical Scope Hierarchy**: A sub-guide must have a strictly smaller scope index than its parent. When `RelaxedSubguides` is `false`, the child scope must be *exactly one tier below* the parent.
3. **Non-Leaf Decomposition (`RequireSubguides`)**: When `RequireSubguides` is `true`, any guide above the base scope tier is required to decompose into at least one sub-guide.

## Segment Coverage and Pre-Flight Link Simulation

For every parent guide, `ValidateSnapshot` resolves each child's `segment` specification via `ResolveSegment` and compares the aggregated intervals to reject overlapping line ranges, lines past the end of the guide, and uncovered gaps (when `strict_coverage: true`).

To prevent CLI commands (`qst link`) from writing invalid edges to disk, `ValidatePrerequisiteLink` and `ValidateSubGuideLink` clone the guide map in memory, apply the candidate link, and check its scopes, its segment, and `checkAcyclic` as a pre-flight simulation before mutating any file.
