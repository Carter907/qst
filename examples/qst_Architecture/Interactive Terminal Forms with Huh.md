---
scope: primitive
prerequisites:
  - Testable Cobra Output Channels and Exit Interception
sub_guides: []
tags: [cli, tui, huh, interactive]
---

# Interactive Terminal Forms with Huh

Some authoring commands in `cmd/` (`add`, `link`, `unlink`, `format`) support a dual-mode user experience: they can be driven non-interactively via CLI flags in scripts, or interactively (`-i`) via terminal UI (TUI) forms powered by `charm.land/huh/v2`.

## Dynamic Form Construction from Graph State

Rather than presenting static text prompts, commands first load the target knowledge graph and dynamically populate `huh.NewSelect` options from live graph entities. The forms are in `cmd/forms.go`:

* **`qst add` (`promptAddGuide`)**:
  * Populates the **Scope** selector directly from the manifest's `Scopes`.
  * Takes prerequisites and tags as comma-separated text.
* **`qst link` / `qst unlink` (`promptLinkGuide`, `promptUnlinkGuide`)**:
  * Lets the user choose between horizontal (`prereq`) and vertical (`subguide`) links and offers only candidate guides whose scope fits, or only the links that exist.
* **`qst format` (`promptFormatGuide`)**:
  * Asks for the scope and tags of each file that has no frontmatter, with an option to skip it.

## Validation Before Writing

The forms only collect answers. The command then passes them to the same engine functions as the flags, which check the scopes, segments, and cycles before anything is written to disk, so both modes follow the same rules.
