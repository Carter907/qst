---
scope: component
prerequisites:
  - CLI Command Architecture and Dual-Mode UX
  - Graph Indexing Analytics and KNG Packaging
sub_guides:
  - guide: Automated CLI Markdown Documentation Generator
    segment: 12-18
tags: [cli, inspect, stats, docgen, ci]
---

# Graph Inspection Diagnostics and CI Documentation Parity

Beyond authoring mutations, `cmd/` and `internal/tools/docgen` provide read-only diagnostic commands (`inspect`, `coverage`, `stats`, `list`, `view`, `validate`) and automated CI quality gates.

## Read-Only Graph Introspection Commands

* **`qst inspect` & `qst coverage` (`cmd/inspect.go`, `cmd/coverage.go`)**: Resolves the target guide's sub-guide `segment` ranges (`graph.AnalyzeGuideCoverage`) and prints either a one-line coverage summary or a line-by-line annotated source listing (`-c` / `--coverage`) showing exactly which child guide covers each line of the parent guide.
* **`qst stats` & `qst list` (`cmd/stats.go`, `cmd/list.go`)**: Uses `graph.ComputeStats`, `LongestPrerequisiteChain`, and `MaxSubguideDepth` to report total guide counts, scope breakdowns, and orphan guides, and lists guides filtered by `--scope` and `--tags`.
* **`qst view` (`cmd/view.go`)**: Exports either the global DAG (`mermaid.Graph`) or a localized 1-hop guide subgraph (`--guide` via `mermaid.Guide`) as Mermaid text to stdout.

## Automated CLI Documentation and Repository Verification

To keep contributor documentation and example graphs continuously verified, the repository enforces a verification pipeline in `.github/workflows/go.yml`:
1. `golangci-lint` (static analysis, including unhandled `io.Writer` or `fmt.Fprintf` errors).
2. `go build -v ./...` (compilation check across all packages and tools).
3. `go run ./internal/tools/docgen -out ./docs/cli -format markdown` followed by `git diff --exit-code docs/cli/` (guaranteeing `docs/cli/*.md` matches the Cobra command definitions in `cmd/`).
4. `go test -v ./...` (executing unit tests alongside `TestExamplesAreValid`, which validates every knowledge graph inside `examples/`).
