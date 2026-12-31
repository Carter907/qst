---
scope: primitive
prerequisites:
  - Guide and Manifest Data Models
sub_guides: []
tags: [graph, parser, yaml, serialization]
---

# Line-Preserving Frontmatter Parser

Standard Markdown frontmatter libraries typically parse the document into an abstract buffer, stripping original line endings or reformatting the markdown body on write. In `engine/graph/frontmatter.go`, `qst` implements a custom parser (`findFrontmatter`) that works on byte offsets, so that CLI mutations (`qst link`, `qst tag`, `qst rename`) never alter user-authored Markdown bodies or line numbers.

## Frontmatter Extraction (`findFrontmatter`)

```go
func findFrontmatter(content []byte) (state FrontmatterState, start, end int)
```

1. **Exact Boundary Indexing**: It scans for the opening and closing `---` delimiters and returns the byte offsets of the lines between them. A byte order mark before the opening delimiter is allowed.
2. **Three States**: The result is `FrontmatterNone`, `FrontmatterValid`, or `FrontmatterMalformed`, so a guide with a broken block is never treated as one without a block.

## Surgical In-Place Metadata Updates (`replaceFrontmatter`)

When `replaceFrontmatter(content, meta)` mutates a guide's frontmatter, it joins the new YAML between the untouched bytes on both sides:

```go
data, err := marshalFrontmatter(meta, lineEnding(content[:start]))
if err != nil {
	return nil, err
}
return bytes.Join([][]byte{content[:start], data, content[end:]}, nil), nil
```

* **Splice Reconstruction**: `content[end:]` (the closing `---` and entire Markdown body) is copied back byte for byte.
* **Line-Ending Detection**: `lineEnding` looks at the opening delimiter's line. If it ends in `"\r\n"`, the new YAML does too.
* **Preventing YAML `null` Pollution**: In `gopkg.in/yaml.v3`, a `nil` slice marshals as `null` (`prerequisites: null`), whereas an initialized empty slice marshals as `prerequisites: []`. `marshalFrontmatter` replaces `nil` slices before `yaml.Marshal` to keep guide frontmatter clean and uniform.
* **Manifest Fallback**: `LoadManifest` reads `manifest.yaml` first and transparently falls back to `quest.yaml` for backwards compatibility with early graph repositories.
