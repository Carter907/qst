package graph

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// ResolvedSegment represents a single resolved 1-based inclusive line range
// along with the selector token that produced it.
type ResolvedSegment struct {
	StartLine int
	EndLine   int
	Selector  string // Raw selector token (e.g. "@compiler", "# Intro", "10-20")
	IsLine    bool   // True when Selector is a numeric line/range selector
}

type bodyHeading struct {
	line  int
	level int
	text  string
}

type bodyStructure struct {
	lines       []string
	headings    []bodyHeading
	markers     map[string][][2]int
	markerOrder []string
	markerErr   error
}

// isValidMarkerID validates that a marker identifier consists of non-empty [a-zA-Z0-9_-].
func isValidMarkerID(id string) bool {
	if id == "" {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			continue
		}
		return false
	}
	return true
}

// parseFenceLine detects CommonMark fenced code block opening/closing delimiters.
// Returns (fenceChar, fenceLen, isValidClose, ok).
func parseFenceLine(line string) (byte, int, bool, bool) {
	// Up to 3 leading spaces are allowed before a code fence.
	spaces := 0
	for spaces < len(line) && spaces < 3 && line[spaces] == ' ' {
		spaces++
	}
	rest := line[spaces:]
	if len(rest) < 3 {
		return 0, 0, false, false
	}
	ch := rest[0]
	if ch != '`' && ch != '~' {
		return 0, 0, false, false
	}
	count := 0
	for count < len(rest) && rest[count] == ch {
		count++
	}
	if count < 3 {
		return 0, 0, false, false
	}
	trailing := rest[count:]
	isOnlyWS := strings.TrimSpace(trailing) == ""
	// Backtick info strings cannot contain backticks.
	if ch == '`' && strings.ContainsRune(trailing, '`') {
		return 0, 0, false, false
	}
	return ch, count, isOnlyWS, true
}

// parseATXHeading parses a CommonMark ATX heading line (1..6 '#' followed by whitespace).
func parseATXHeading(line string) (level int, text string, ok bool) {
	// Up to 3 leading spaces are allowed before an ATX heading.
	spaces := 0
	for spaces < len(line) && spaces < 3 && line[spaces] == ' ' {
		spaces++
	}
	rest := line[spaces:]
	if len(rest) == 0 || rest[0] != '#' {
		return 0, "", false
	}
	count := 0
	for count < len(rest) && rest[count] == '#' {
		count++
	}
	if count < 1 || count > 6 {
		return 0, "", false
	}
	after := rest[count:]
	if len(after) > 0 && after[0] != ' ' && after[0] != '\t' {
		return 0, "", false
	}
	title := strings.TrimSpace(after)
	// Strip optional closing sequence of '#' preceded by space or tab.
	if trimmedRight := strings.TrimRight(title, "#"); len(trimmedRight) < len(title) {
		if trimmedRight == "" {
			title = ""
		} else if last := trimmedRight[len(trimmedRight)-1]; last == ' ' || last == '\t' {
			title = strings.TrimSpace(trimmedRight)
		}
	}
	return count, title, true
}

// parseHeadingSelector parses a heading selector token like "# Intro" or "## Linking".
func parseHeadingSelector(token string) (level int, text string, err error) {
	count := 0
	for count < len(token) && token[count] == '#' {
		count++
	}
	if count < 1 || count > 6 {
		return 0, "", fmt.Errorf("invalid heading selector '%s': heading level must be 1 to 6 '#' characters", token)
	}
	after := token[count:]
	if len(after) == 0 || (after[0] != ' ' && after[0] != '\t') {
		return 0, "", fmt.Errorf("invalid heading selector '%s': expected space and heading title after '#'", token)
	}
	title := strings.TrimSpace(after)
	if trimmedRight := strings.TrimRight(title, "#"); len(trimmedRight) < len(title) {
		if trimmedRight == "" {
			title = ""
		} else if last := trimmedRight[len(trimmedRight)-1]; last == ' ' || last == '\t' {
			title = strings.TrimSpace(trimmedRight)
		}
	}
	if title == "" {
		return 0, "", fmt.Errorf("invalid heading selector '%s': heading title cannot be empty", token)
	}
	return count, title, nil
}

// scanBodyStructure inspects a guide body once to extract headings and inline segment markers,
// ignoring lines inside fenced code blocks.
func scanBodyStructure(body string) bodyStructure {
	bs := bodyStructure{
		markers: make(map[string][][2]int),
	}
	if body == "" {
		return bs
	}

	normalized := strings.ReplaceAll(body, "\r\n", "\n")
	bs.lines = strings.Split(normalized, "\n")

	inFence := false
	var fenceChar byte
	fenceLen := 0

	openMarkers := make(map[string]int) // markerID -> opening 1-based line
	seenMarker := make(map[string]bool)
	recordMarkerOrder := func(id string) {
		if !seenMarker[id] {
			seenMarker[id] = true
			bs.markerOrder = append(bs.markerOrder, id)
		}
	}

	for i, line := range bs.lines {
		lineNum := i + 1

		if ch, length, isOnlyWS, ok := parseFenceLine(line); ok {
			if !inFence {
				inFence = true
				fenceChar = ch
				fenceLen = length
				continue
			}
			if ch == fenceChar && length >= fenceLen && isOnlyWS {
				inFence = false
				continue
			}
		}
		if inFence {
			continue
		}

		// Detect ATX headings
		if level, text, ok := parseATXHeading(line); ok && text != "" {
			bs.headings = append(bs.headings, bodyHeading{
				line:  lineNum,
				level: level,
				text:  text,
			})
			continue
		}

		// Detect inline segment markers: <!-- @id --> and <!-- /@id -->
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "<!--") && strings.HasSuffix(trimmed, "-->") && len(trimmed) >= 7 {
			inner := strings.TrimSpace(trimmed[4 : len(trimmed)-3])
			if strings.HasPrefix(inner, "@") {
				id := inner[1:]
				if !isValidMarkerID(id) {
					if bs.markerErr == nil {
						bs.markerErr = fmt.Errorf("invalid opening segment marker on line %d: %s", lineNum, trimmed)
					}
					continue
				}
				recordMarkerOrder(id)
				if prevLine, alreadyOpen := openMarkers[id]; alreadyOpen {
					if bs.markerErr == nil {
						bs.markerErr = fmt.Errorf("nested segment marker '@%s' on line %d (already opened on line %d)", id, lineNum, prevLine)
					}
					continue
				}
				openMarkers[id] = lineNum
			} else if strings.HasPrefix(inner, "/@") {
				id := inner[2:]
				if !isValidMarkerID(id) {
					if bs.markerErr == nil {
						bs.markerErr = fmt.Errorf("invalid closing segment marker on line %d: %s", lineNum, trimmed)
					}
					continue
				}
				recordMarkerOrder(id)
				startLine, isOpen := openMarkers[id]
				if !isOpen {
					if bs.markerErr == nil {
						bs.markerErr = fmt.Errorf("unmatched closing segment marker '/@%s' on line %d", id, lineNum)
					}
					continue
				}
				delete(openMarkers, id)

				// Require at least one non-whitespace line between open and close markers.
				hasContent := false
				for l := startLine + 1; l < lineNum; l++ {
					if strings.TrimSpace(bs.lines[l-1]) != "" {
						hasContent = true
						break
					}
				}
				if !hasContent {
					if bs.markerErr == nil {
						bs.markerErr = fmt.Errorf("empty segment marker '@%s' on lines %d-%d: markers must enclose content", id, startLine, lineNum)
					}
					continue
				}
				bs.markers[id] = append(bs.markers[id], [2]int{startLine, lineNum})
			}
		}
	}

	if bs.markerErr == nil && len(openMarkers) > 0 {
		// Deterministic error reporting: pick the earliest unclosed marker by line number.
		var earliestID string
		earliestLine := 0
		for id, l := range openMarkers {
			if earliestLine == 0 || l < earliestLine || (l == earliestLine && id < earliestID) {
				earliestID = id
				earliestLine = l
			}
		}
		bs.markerErr = fmt.Errorf("unclosed segment marker '@%s' opened on line %d", earliestID, earliestLine)
	}

	return bs
}

// resolveLineRangeToken parses a single numeric line or range token like "4" or "10-20".
func resolveLineRangeToken(token string) ([2]int, error) {
	bounds := strings.Split(token, "-")
	if len(bounds) == 1 {
		line, err := strconv.Atoi(strings.TrimSpace(bounds[0]))
		if err != nil {
			return [2]int{}, fmt.Errorf("invalid line number: %w", err)
		}
		if line < 1 {
			return [2]int{}, fmt.Errorf("line number must be positive: %d", line)
		}
		return [2]int{line, line}, nil
	}
	if len(bounds) != 2 {
		return [2]int{}, fmt.Errorf("invalid range format: %s", token)
	}
	start, err := strconv.Atoi(strings.TrimSpace(bounds[0]))
	if err != nil {
		return [2]int{}, fmt.Errorf("invalid start line: %w", err)
	}
	end, err := strconv.Atoi(strings.TrimSpace(bounds[1]))
	if err != nil {
		return [2]int{}, fmt.Errorf("invalid end line: %w", err)
	}
	if start < 1 {
		return [2]int{}, fmt.Errorf("start line must be positive: %d", start)
	}
	if start > end {
		return [2]int{}, fmt.Errorf("start line %d is greater than end line %d", start, end)
	}
	return [2]int{start, end}, nil
}

// resolveHeadingToken resolves a heading selector against a pre-scanned bodyStructure.
func resolveHeadingToken(body string, bs bodyStructure, token string) ([2]int, error) {
	selLevel, selText, err := parseHeadingSelector(token)
	if err != nil {
		return [2]int{}, err
	}

	var matchIndices []int
	for idx, h := range bs.headings {
		if h.level == selLevel && strings.EqualFold(h.text, selText) {
			matchIndices = append(matchIndices, idx)
		}
	}

	if len(matchIndices) == 0 {
		return [2]int{}, fmt.Errorf("heading selector '%s' not found in guide body", token)
	}
	if len(matchIndices) > 1 {
		return [2]int{}, fmt.Errorf("heading selector '%s' is ambiguous (matches %d headings in guide body)", token, len(matchIndices))
	}

	matchIdx := matchIndices[0]
	startLine := bs.headings[matchIdx].line

	// Span until the line before the next heading of equal or higher level (smaller or equal '#'-count).
	for j := matchIdx + 1; j < len(bs.headings); j++ {
		if bs.headings[j].level <= selLevel {
			endLine := bs.headings[j].line - 1
			if endLine < startLine {
				endLine = startLine
			}
			return [2]int{startLine, endLine}, nil
		}
	}

	// No subsequent heading of equal or higher level: span to the end of body content.
	// Exclude the synthetic trailing empty line caused by a POSIX EOF newline.
	endLine := len(bs.lines)
	if endLine > startLine && hasTrailingNewline(body) {
		endLine--
	}
	if endLine < startLine {
		endLine = startLine
	}
	return [2]int{startLine, endLine}, nil
}

// resolveMarkerToken resolves an inline marker selector like "@compiler" against a pre-scanned bodyStructure.
func resolveMarkerToken(bs bodyStructure, token string) ([][2]int, error) {
	id := token[1:]
	if !isValidMarkerID(id) {
		return nil, fmt.Errorf("invalid marker selector '%s': identifier must contain only letters, digits, '_' or '-'", token)
	}
	if bs.markerErr != nil {
		return nil, bs.markerErr
	}
	ranges, ok := bs.markers[id]
	if !ok || len(ranges) == 0 {
		return nil, fmt.Errorf("marker selector '%s' not found in guide body", token)
	}
	return ranges, nil
}

// ResolveSegmentDetails resolves a polymorphic segment string (supporting numeric line ranges,
// heading selectors like "# Intro", and inline body markers like "@compiler", freely mixed via commas)
// against a guide body, returning each resolved line range paired with its selector token.
// Stray commas are ignored, but a segment without any selector is an error.
func ResolveSegmentDetails(body, segmentStr string) ([]ResolvedSegment, error) {
	var bs bodyStructure
	scanned := false
	ensureScanned := func() {
		if !scanned {
			bs = scanBodyStructure(body)
			scanned = true
		}
	}

	var resolved []ResolvedSegment
	parts := strings.SplitSeq(segmentStr, ",")
	for p := range parts {
		token := strings.TrimSpace(p)
		if token == "" {
			continue
		}

		switch {
		case strings.HasPrefix(token, "#"):
			ensureScanned()
			r, err := resolveHeadingToken(body, bs, token)
			if err != nil {
				return nil, err
			}
			resolved = append(resolved, ResolvedSegment{
				StartLine: r[0],
				EndLine:   r[1],
				Selector:  token,
				IsLine:    false,
			})

		case strings.HasPrefix(token, "@"):
			ensureScanned()
			ranges, err := resolveMarkerToken(bs, token)
			if err != nil {
				return nil, err
			}
			for _, r := range ranges {
				resolved = append(resolved, ResolvedSegment{
					StartLine: r[0],
					EndLine:   r[1],
					Selector:  token,
					IsLine:    false,
				})
			}

		default:
			r, err := resolveLineRangeToken(token)
			if err != nil {
				return nil, err
			}
			resolved = append(resolved, ResolvedSegment{
				StartLine: r[0],
				EndLine:   r[1],
				Selector:  token,
				IsLine:    true,
			})
		}
	}

	if len(resolved) == 0 {
		return nil, fmt.Errorf("segment %q contains no selectors", segmentStr)
	}
	return resolved, nil
}

// ResolveSegments resolves a polymorphic segment string against a guide body into 1-based inclusive line ranges.
func ResolveSegments(body, segmentStr string) ([][2]int, error) {
	details, err := ResolveSegmentDetails(body, segmentStr)
	if err != nil {
		return nil, err
	}
	ranges := make([][2]int, len(details))
	for i, d := range details {
		ranges[i] = [2]int{d.StartLine, d.EndLine}
	}
	return ranges, nil
}

// ValidateBodyMarkers checks a guide body for malformed segment markers (unclosed, unmatched,
// nested, empty, or invalid syntax) and optionally ensures every marker defined in the body
// is referenced by at least one sub_guide (when referencedMarkers is non-nil).
func ValidateBodyMarkers(body string, referencedMarkers map[string]bool) error {
	if body == "" {
		return nil
	}
	bs := scanBodyStructure(body)
	if bs.markerErr != nil {
		return bs.markerErr
	}
	if referencedMarkers != nil {
		for _, id := range bs.markerOrder {
			if !referencedMarkers[id] {
				return fmt.Errorf("unreferenced segment marker '@%s' in guide body (not referenced by any sub_guide)", id)
			}
		}
	}
	return nil
}

// FormatResolvedRanges formats a slice of resolved 1-based line ranges into a concise display string
// such as "L5-12" or "L3, L10-15".
func FormatResolvedRanges(ranges [][2]int) string {
	if len(ranges) == 0 {
		return ""
	}
	sorted := append([][2]int(nil), ranges...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][0] == sorted[j][0] {
			return sorted[i][1] < sorted[j][1]
		}
		return sorted[i][0] < sorted[j][0]
	})
	parts := make([]string, len(sorted))
	for i, r := range sorted {
		if r[0] == r[1] {
			parts[i] = fmt.Sprintf("L%d", r[0])
		} else {
			parts[i] = fmt.Sprintf("L%d-%d", r[0], r[1])
		}
	}
	return strings.Join(parts, ", ")
}

// HasResilientSelectors reports whether segmentStr contains any non-numeric selector
// (heading selector '#' or marker selector '@').
func HasResilientSelectors(segmentStr string) bool {
	for p := range strings.SplitSeq(segmentStr, ",") {
		token := strings.TrimSpace(p)
		if strings.HasPrefix(token, "#") || strings.HasPrefix(token, "@") {
			return true
		}
	}
	return false
}
