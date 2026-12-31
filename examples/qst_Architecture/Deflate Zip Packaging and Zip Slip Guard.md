---
scope: primitive
prerequisites:
  - Guide and Manifest Data Models
sub_guides: []
tags: [graph, archive, security, zip]
---

# Deflate Zip Packaging and Zip Slip Guard

Knowledge graphs in `qst` can be packaged into portable, single-file `.kng` archives via `qst form` and extracted via `qst free`. The implementation in `engine/archive/archive.go` uses standard Deflate compression with strict entry filtering and path traversal protection.

## Archive Entry Filtering (`belongs`)

When `Pack` walks a knowledge graph directory, it skips hidden directories (`.*`), `public/`, and `node_modules/`, and filters files through an explicit whitelist:
* **Manifests**: `manifest.yaml`, `manifest.yml`, `quest.yaml`, `quest.yml`.
* **Guides & Diagrams**: guide `.md` files, `.mmd`, `.mermaid`.
* **Static Media**: `.png`, `.jpg`, `.jpeg`, `.svg`, `.gif`, `.webp`.
* **Study Files**: `items.yaml`, and the YAML files in `quizzes/` and `curriculums/`.
* **Excluded**: Hidden files (`.*`) and `.kng` archives (preventing recursive archive bloat).

`Pack` returns every other file it left out, and `qst form` lists them so that nothing goes missing silently.

## Cross-Platform Zip Header Normalization

Windows uses backslashes (`\`) for `filepath.Rel`, which violates the ZIP specification if written directly into archive entry headers. `Pack` normalizes every entry path with `filepath.ToSlash`, and `packFile` forces `zip.Deflate`:

```go
header.Name = rel // with forward slashes, so that it unpacks on every system
header.Method = zip.Deflate
```

## Zip Slip Directory Traversal Protection (`Unpack`)

When extracting a `.kng` archive, a maliciously crafted archive entry like `../../etc/cron.d/pwn` could escape the destination directory. `Unpack` neutralizes Zip Slip before creating each directory or file:

```go
outPath := filepath.Join(destDir, f.Name)
rel, err := filepath.Rel(destDir, outPath)
if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
	return fmt.Errorf("illegal file path: %s", f.Name)
}
```

Checking the *relative* path is critical: comparing full paths with `strings.HasPrefix` would falsely accept a sibling directory with a shared prefix (e.g., `/tmp/graph-evil` when `destDir` is `/tmp/graph`).
