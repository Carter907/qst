---
scope: architecture
prerequisites: []
sub_guides:
  - guide: Knowledge Graph Core Engine
    segment: 16-18
  - guide: CLI and Interactive Tooling Layer
    segment: 20-22
tags: [architecture, overview, qst, design]
---

# qst System Architecture

`qst` ("Quest") is an authoring, validation, and packaging system for structured human knowledge. It models a subject domain as a two-dimensional Directed Acyclic Graph (DAG) of Markdown guides governed by horizontal **prerequisite** chains and vertical **sub-guide** decompositions.

```mermaid
flowchart TD
    CLI["CLI & Interactive Tooling Layer (cmd/, internal/tools/docgen)"]
    Graph["Knowledge Graph Core Engine (engine/)"]
    Disk[("Markdown Guides (.md), manifest.yaml, & .kng Archives")]

    CLI -->|"Mutations, Inspection & Packaging"| Graph
    Graph <-->|"Line-Preserving I/O & Deflate Zip"| Disk
```

## 1. The Knowledge Graph Core Engine (`engine/`)

At the foundation of the repository is `engine/`, a set of domain packages with zero terminal UI or HTTP dependencies, which [Quest](https://github.com/Carter907/quest) also imports to read, publish, and edit graphs. `engine/graph` defines the guide and manifest data models, parses YAML frontmatter while preserving exact CRLF/LF line endings and post-frontmatter body line counts, validates horizontal scope equality, vertical scope hierarchy, segment line coverage, and 3-color DFS acyclicity, and builds inverted graph indices (`GraphIndex`). `engine/workspace` executes reference-safe renames and deletions across guides, tours, and study files, and `engine/archive` packages portable `.kng` Deflate archives with Zip Slip protection.

## 2. The CLI and Interactive Tooling Layer (`cmd/`, `internal/tools/docgen`)

At the outer boundary is `cmd/` and `internal/tools/docgen`, which expose `qst`'s capabilities through a testable Cobra CLI hierarchy and interactive `charm.land/huh/v2` terminal forms. By routing all I/O through captured Cobra streams and an interceptable `exitFunc`, every authoring, inspection (`inspect`, `coverage`, `stats`, `view`), and archiving (`form`, `free`) command is verified in-process alongside automated CLI documentation parity (`docgen`) in CI.
