# Versioning

`qst` and [`quest`](https://github.com/Carter907/quest) follow [Semantic Versioning](https://semver.org). Each has its own version number, so `qst` 0.2 and `quest` 0.2 aren't related. To find out which versions can open a graph, see [Format Version](format.md#format-version).

## Choosing a Number

| Part | Before 1.0 | From 1.0 |
|---|---|---|
| Major | Stays 0 | Breaking changes |
| Minor | New features or breaking changes | New features |
| Patch | Only fixes | Only fixes |

Changes to documentation, CI or the landing site don't need a release. Version 1.0 is a decision to keep the tools stable. It doesn't have to follow 0.9.

## Breaking Changes

A change is breaking if something that worked stops working after an update:

- **Both tools:** a command or flag is removed or changes meaning, or a valid graph is refused.
- **`qst`:** an exit code changes, or an existing `.kng` archive can't be opened.
- **`quest`:** an MCP tool's name or inputs change so that existing calls fail. Or saved practice history, notes, learners or progress on a shared website can't be read.

Go packages, the wording of messages and the look of pages aren't covered.

Mark the commit with `!`, as in `feat(cmd)!: ...`, and explain the change under "Before you update" in the release notes.

A new manifest format isn't breaking, because existing graphs still open. Release it as a minor version of each tool, and mention it under "Before you update", because older versions refuse graphs that use it.

## Tags

- **Name:** `vX.Y.Z`, such as `v0.2.0`. Older releases of `quest` are tagged `quest-vX.Y.Z`.
- **Place:** an annotated tag on a commit in `main`.
- **Never move or reuse a tag.** Go's module proxy keeps the first copy it sees. If a release is broken, fix it in a new patch version.

## Release Candidates

A release candidate is optional, and only for testing a release that is otherwise finished. Name it `v0.2.0-rc.1`, then `v0.2.0-rc.2`, with the dot so that `rc.10` sorts after `rc.9`. Only fixes go in between candidates. Put the final tag on the same commit as the last good one.
