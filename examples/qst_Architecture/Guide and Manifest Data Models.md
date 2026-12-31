---
scope: primitive
prerequisites: []
sub_guides: []
tags: [graph, models, yaml, frontmatter]
---

# Guide and Manifest Data Models

The foundational domain structures of `qst` reside in `engine/graph` (`graph.go` and `frontmatter.go`) and model a knowledge graph as a two-dimensional Directed Acyclic Graph (DAG) with **horizontal prerequisite edges** and **vertical sub-guide edges**.

## Core Guide Structures

Each Markdown file in a knowledge graph is parsed into a `GuideDetailDTO` containing both filesystem identity and YAML frontmatter metadata. These are its main fields, without the JSON tags that [Quest](https://github.com/Carter907/quest) uses:

```go
type SubGuideDTO struct {
	Guide   string `yaml:"guide"`
	Segment string `yaml:"segment"`
}

type GuideDetailDTO struct {
	ID            string        `yaml:"-"`
	Scope         string        `yaml:"scope"`
	Path          string        `yaml:"-"`
	Body          string        `yaml:"-"`
	LineCount     int           `yaml:"-"`
	Prerequisites []string      `yaml:"prerequisites"`
	SubGuides     []SubGuideDTO `yaml:"sub_guides"`
	Tags          []string      `yaml:"tags"`
}
```

`GuideMetadata` holds just the four frontmatter fields, and is what commands write back to a guide.

### Low-Level Design Choices
* **Filename-Stem Identity (`ID`)**: Rather than duplicating an `id` field inside YAML frontmatter (which risks desynchronization when files are moved or renamed), a guide's `ID` is derived directly from its filename without the extension.
* **Post-Frontmatter `LineCount`**: `LineCount` records only the lines *after* the closing `---` frontmatter delimiter (`countBodyLines(Body)`). This ensures that editing YAML metadata (such as adding tags or prerequisites) never shifts the line numbers referenced by `SubGuideDTO.Segment` ranges.
* **Empty Guides**: The validator reports a guide whose `Body` has only whitespace as `guide_empty_body`.

## Manifest Configuration (`manifest.yaml`)

Graph-wide invariants and curriculum tours are governed by `GraphDTO`. These are the fields it reads from the manifest:

```go
type GraphDTO struct {
	Format           int         `yaml:"format"`
	Title            string      `yaml:"title"`
	Description      string      `yaml:"description"`
	Subjects         []string    `yaml:"subjects"`
	Authors          []string    `yaml:"authors"`
	License          string      `yaml:"license"`
	Sources          []SourceDTO `yaml:"sources"`
	Scopes           []string    `yaml:"scopes"`
	RelaxedSubguides bool        `yaml:"relaxed_subguides"`
	StrictCoverage   bool        `yaml:"strict_coverage"`
	RequireSubguides bool        `yaml:"require_subguides"`
	Tours            []TourDTO   `yaml:"tours"`
}
```

The `Scopes` slice is **order-significant**: index `0` represents the smallest, most granular scope (e.g., `definition` or `primitive`), while higher indices represent progressively broader synthesis tiers.
