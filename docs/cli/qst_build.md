## qst build

Compile the knowledge graph into a static HTML website

### Synopsis

Compile the knowledge graph into a static HTML website.

The graph must pass 'qst validate'. If it doesn't, nothing is written. Use 'qst serve' to preview a graph that isn't valid yet.

Pages and media that an earlier build created and the graph no longer contains are removed from the output folder. Files you added there yourself are kept. The build lists what it created in .qst-build.json in that folder, so keep that file between builds.

By default, the compiler fetches KaTeX and Mermaid vendor assets over HTTP and caches them in your local user cache directory (~/.cache/qst/vendor).
Use --offline to skip all network requests and compile using local assets.
Use --vendor-dir or the QST_VENDOR_DIR environment variable to provide custom pre-downloaded vendor assets.

```
qst build [directory] [flags]
```

### Examples

```
# Standard build with online assets
qst build . --out ./public

# Offline build (reuses cached assets or builds without external downloads)
qst build . --out ./public --offline

# Offline build using a specific vendor assets directory
qst build . --out ./public --offline --vendor-dir /path/to/vendor
```

### Options

```
  -h, --help                help for build
      --offline             Build site without downloading external vendor assets (KaTeX, Mermaid)
  -o, --out string          Output directory for the compiled site (default "public")
      --vendor-dir string   Custom directory containing vendor assets (katex, mermaid)
```

### SEE ALSO

* [qst](qst.md)	 - Create, check and share knowledge graphs written in Markdown

