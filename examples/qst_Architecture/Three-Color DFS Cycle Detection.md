---
scope: primitive
prerequisites:
  - Guide and Manifest Data Models
sub_guides: []
tags: [graph, validator, algorithms, dag]
---

# Three-Color DFS Cycle Detection

A knowledge graph must remain strictly acyclic across both **horizontal prerequisite edges** and **vertical sub-guide edges**. In `engine/graph/validate.go`, `detectCycles` implements a deterministic three-color Depth-First Search (DFS) that both detects cycles and reconstructs the exact human-readable cycle chain. `ValidateSnapshot` runs it once for each kind of edge.

## Three-Color State Machine

Each guide ID in the traversal maintains one of three states:

```go
const (
	unvisited = 0 // White: node has not been visited yet
	visiting  = 1 // Gray:  node is on the active recursion stack
	visited   = 2 // Black: node and all its descendants are explored
)
```

```mermaid
stateDiagram-v2
    [*] --> unvisited
    unvisited --> visiting : Enter dfs(id)
    visiting --> visiting : Edge to 'visiting' neighbor (Cycle Detected!)
    visiting --> visited : All neighbors explored
```

## Deterministic Traversal and Cycle Reconstruction

Because Go map iteration order is randomized, iterating directly over the guide map would produce non-deterministic error messages when a graph contains multiple cycles. The validator sorts all guide IDs alphabetically before initiating outer DFS roots.

At each node, `dfs(u)` pushes `u` onto the active `stack` and records its position in `stackIdx`. An edge to a node that is still `visiting` closes a cycle:

```go
case visiting:
	cyc := append([]string(nil), stack[stackIdx[v]:]...)
	canon := canonicalizeCycle(cyc)
	key := strings.Join(canon, "\x00")
	if !seenCycles[key] {
		seenCycles[key] = true
		cycles = append(cycles, canon)
	}
```

By slicing `stack[stackIdx[v]:]` from the ancestor where `v` first entered the recursion stack, the error message strips unrelated prefix nodes and reports only the closed loop (e.g., `Prerequisite cycle detected: GuideA -> GuideB -> GuideA`). `canonicalizeCycle` rotates the loop to start at its alphabetically first guide, so the same cycle is reported only once. The search then continues, so one run can report several cycles.

Before `qst link` or `qst add` writes a new link, `checkAcyclic` in `guide_edit.go` runs a similar search that follows both kinds of edge together and stops at the first cycle.
