---
scope: primitive
prerequisites:
  - Guide and Manifest Data Models
sub_guides: []
tags: [graph, index, analytics, dag]
---

# Inverted Graph Index and Degree Metrics

While a guide's frontmatter stores *outgoing* edges (`Prerequisites` and `SubGuides`), drawing back-links and finding the guides that build on another guide require fast *incoming* edge lookups. `index.go`, `stats.go`, and `analytics.go` in `engine/graph` provide an inverted reference index, orphan detection, and memoized DAG traversal metrics.

## Inverted Reference Index (`GraphIndex`)

`BuildIndex(guides map[string]GuideDetailDTO, manifest *GraphDTO) *GraphIndex` performs a single pass over all guides and tours to populate reverse adjacency maps:

```go
type GraphIndex struct {
	Dependents   map[string][]string // Guide ID -> incoming prereq guides (dependents)
	ParentGuides map[string][]string // Guide ID -> incoming subguides (parents)
	Tours        map[string][]string // Guide ID -> tour names containing this guide
}
```

* **Edge Direction**:
  * For a horizontal prerequisite `p` declared on `id`, `p` gains `id` in `Dependents[p]`.
  * For a vertical sub-guide `s.Guide` declared on `id`, `s.Guide` gains `id` in `ParentGuides[s.Guide]`.
* **Stable Order**: Guides are visited in ID order, so the lists are the same on every run. Links to guides that don't exist are ignored.

## Orphan Detection (`stats.go`)

`ComputeStats` lists a guide in `OrphanGuideIDs` when it has no links in either direction and isn't in any tour, meaning it participates in neither horizontal prerequisite chains nor vertical scope decompositions.

## Memoized DAG Path Analytics (`analytics.go`)

For `qst stats`, two dynamic programming traversals compute structural depth across the graph:
1. **`LongestPrerequisiteChain(guides)`**: Uses a `memo map[string][]string` and a `visiting map[string]bool` cycle guard to compute the longest sequential horizontal prerequisite path ending at each node.
2. **`MaxSubguideDepth(guides)`**: Recursively evaluates `1 + maxChildDepth` across `SubGuides` with memoization to report the deepest vertical decomposition hierarchy in the graph.
