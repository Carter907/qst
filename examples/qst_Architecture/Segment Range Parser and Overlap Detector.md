---
scope: primitive
prerequisites:
  - Guide and Manifest Data Models
sub_guides: []
tags: [graph, validator, segments, coverage]
---

# Segment Range Parser and Overlap Detector

Vertical `sub_guides` links require a `segment` string (such as `"4-8, 12-15"`, `"# Intro"`, or `"@setup"`) that maps the child guide to the exact line ranges of the parent guide's Markdown body. In `engine/graph`, `segments.go` resolves these strings and `validate.go` enforces interval validity, non-overlapping ranges, and optional 100% line coverage.

## Parsing Segment Expressions (`ResolveSegmentDetails`)

`ResolveSegmentDetails(body, segmentStr string) ([]ResolvedSegment, error)` splits comma-separated selectors using `strings.SplitSeq(segmentStr, ",")` and resolves each one to a start and end line:

* **Lines**: single lines (`"7"` $\to$ 7–7) and hyphenated ranges (`"4-10"` $\to$ 4–10), rejecting non-positive indices or inverted bounds.
* **Headings**: `"# Intro"` covers the lines from that heading up to the next heading of the same or a higher level.
* **Markers**: `"@setup"` covers the lines between a pair of named markers in the body.

## Interval Sorting and Overlap Detection

Across all sub-guides of a parent guide, `ValidateSnapshot` aggregates every resolved interval into `validSegments`, then sorts them lexicographically by start line (breaking ties by end line) and compares neighbors:

```go
for i := 1; i < len(validSegments); i++ {
	prev := validSegments[i-1]
	curr := validSegments[i]
	if curr.start <= prev.end {
		// report subguide_segment_overlap
	}
}
```

Because the intervals are sorted, any overlap—whether partial (`[2, 6]` and `[5, 9]`) or nested (`[2, 10]` and `[4, 6]`)—is guaranteed to make at least one adjacent pair overlap, so a single linear pass is enough to reject the guide.

## Strict Coverage and POSIX Trailing Newlines

When `StrictCoverage` is `true`, every line from `1` to `LineCount` must be covered in guides above the lowest scope, and `collectUncoveredRanges` lists the gaps. POSIX text editors append a trailing `\n` at EOF, which isn't a line of its own, so it is stripped from `Body` before `countBodyLines` counts the lines. Any segment ending past `LineCount` fails validation.
