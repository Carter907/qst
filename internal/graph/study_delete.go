package graph

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	yaml "gopkg.in/yaml.v3"
)

// FileCount is a number of matches in a study file.
type FileCount struct {
	File  string
	Count int
}

// StudyRefs is what deleting a guide does to the study files that name it.
type StudyRefs struct {
	Lists            []FileCount // entries removed from the guide lists of quizzes and curriculums
	QuestionsRemoved int         // questions removed from items.yaml
	QuestionsKept    []FileCount // questions that still name the guide
}

// Pruned returns the number of references removed from quizzes and curriculums.
func (r StudyRefs) Pruned() int {
	total := 0
	for _, c := range r.Lists {
		total += c.Count
	}
	return total
}

// FindStudyRefs returns what deleting a guide would do to the study files. It fails if DeleteGuide
// would fail because of them.
func FindStudyRefs(dirPath, guideID string, withQuestions bool) (StudyRefs, error) {
	_, refs, err := planStudyDelete(dirPath, guideID, withQuestions)
	return refs, err
}

// planStudyDelete works out how to remove a guide from every study file, without writing anything.
func planStudyDelete(dirPath, guideID string, withQuestions bool) ([]studyChange, StudyRefs, error) {
	files, err := loadStudyFiles(dirPath)
	if err != nil {
		return nil, StudyRefs{}, err
	}
	var changes []studyChange
	var refs StudyRefs
	for i := range files {
		f := &files[i]
		if len(f.doc.Content) == 0 {
			continue
		}
		root := f.doc.Content[0]

		var lists []listRemoval
		addList := func(parent *yaml.Node, key string, name func(*yaml.Node) *yaml.Node) int {
			l := listRemoval{parent: parent, key: key}
			for i, entry := range yamlItems(yamlField(parent, key)) {
				if n := name(entry); n != nil && n.Kind == yaml.ScalarNode && strings.TrimSpace(n.Value) == guideID {
					l.entries = append(l.entries, i)
				}
			}
			if len(l.entries) > 0 {
				lists = append(lists, l)
			}
			return len(l.entries)
		}
		questionGuide := func(n *yaml.Node) *yaml.Node { return yamlField(n, "guide_id") }

		pruned := 0
		if strings.HasPrefix(f.rel, "curriculums/") {
			for _, unit := range yamlItems(yamlField(root, "units")) {
				pruned += addList(unit, "guides", curriculumGuide)
			}
		} else {
			pruned = addList(root, "related_guides", func(n *yaml.Node) *yaml.Node { return n })
			if withQuestions && f.rel == "items.yaml" {
				refs.QuestionsRemoved = addList(root, "items", questionGuide)
			} else {
				kept := 0
				for _, item := range yamlItems(yamlField(root, "items")) {
					if n := questionGuide(item); n != nil && strings.TrimSpace(n.Value) == guideID {
						kept++
					}
				}
				if kept > 0 {
					refs.QuestionsKept = append(refs.QuestionsKept, FileCount{f.rel, kept})
				}
			}
		}
		if pruned > 0 {
			refs.Lists = append(refs.Lists, FileCount{f.rel, pruned})
		}
		if len(lists) == 0 {
			continue
		}
		content, err := f.removeEntries(lists)
		if err != nil {
			return nil, StudyRefs{}, err
		}
		changes = append(changes, studyChange{f.path, content})
	}
	return changes, refs, nil
}

// listRemoval says which entries to remove from the list under a mapping's key.
type listRemoval struct {
	parent  *yaml.Node
	key     string
	entries []int
}

// textEdit replaces the bytes from start to end.
type textEdit struct {
	start, end int
	text       string
}

// removeEntries returns the file's content without the given list entries, and with every other
// byte left as it is, apart from "[]" for a list that is now empty.
func (f *studyFile) removeEntries(lists []listRemoval) ([]byte, error) {
	var edits []textEdit
	for _, l := range lists {
		list := yamlField(l.parent, l.key)
		var listEdits []textEdit
		ok := false
		if list.Style&yaml.FlowStyle != 0 {
			listEdits, ok = f.removeFromFlowList(list, l.entries)
		} else {
			listEdits, ok = f.removeFromBlockList(l)
		}
		if !ok {
			return nil, fmt.Errorf("can't remove the guide from '%s' on line %d of %s, so remove it by hand first", l.key, list.Line, f.rel)
		}
		edits = append(edits, listEdits...)
	}
	// Go backwards, so that a change doesn't move the ones still to come.
	slices.SortFunc(edits, func(a, b textEdit) int { return b.start - a.start })
	updated := slices.Clone(f.content)
	for _, e := range edits {
		updated = slices.Replace(updated, e.start, e.end, []byte(e.text)...)
	}

	for _, l := range lists {
		list := yamlField(l.parent, l.key)
		var left []*yaml.Node
		for i, entry := range list.Content {
			if !slices.Contains(l.entries, i) {
				left = append(left, entry)
			}
		}
		list.Content = left
	}
	return f.checked(updated)
}

// offset returns where a node starts in the file's content.
func (f *studyFile) offset(n *yaml.Node) int {
	start := f.lineStart(n.Line)
	return start + len(string([]rune(string(f.content[start:]))[:n.Column-1]))
}

// lineStart returns where a line starts, counting from 1, or the end of the content if there are
// fewer lines.
func (f *studyFile) lineStart(line int) int {
	start := 0
	for range line - 1 {
		i := bytes.IndexByte(f.content[start:], '\n')
		if i < 0 {
			return len(f.content)
		}
		start += i + 1
	}
	return start
}

// removeFromFlowList removes entries from a list written as [a, b], along with their commas.
func (f *studyFile) removeFromFlowList(list *yaml.Node, entries []int) ([]textEdit, bool) {
	// Entries at the end of the list go together, from the end of the last one that stays.
	last := len(list.Content) - 1
	tail := len(list.Content)
	for tail > 0 && slices.Contains(entries, tail-1) {
		tail--
	}
	var edits []textEdit
	for _, i := range entries {
		if i < tail {
			edits = append(edits, textEdit{start: f.offset(list.Content[i]), end: f.offset(list.Content[i+1])})
		}
	}
	if tail <= last {
		end, ok := f.flowEnd(list.Content[last])
		if !ok {
			return nil, false
		}
		start := f.offset(list.Content[0])
		if tail > 0 {
			if start, ok = f.flowEnd(list.Content[tail-1]); !ok {
				return nil, false
			}
		}
		edits = append(edits, textEdit{start: start, end: end})
	}
	return edits, true
}

// flowEnd returns where an entry in a flow list ends.
func (f *studyFile) flowEnd(n *yaml.Node) (int, bool) {
	start := f.offset(n)
	text := string(f.content[start:])
	if n.Kind == yaml.ScalarNode {
		length, ok := scalarLength(text, n)
		return start + length, ok
	}
	depth := 0
	previous := byte('{')
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case (c == '"' || c == '\'') && strings.IndexByte("{[,:", previous) >= 0:
			for i++; i < len(text) && text[i] != c; i++ {
				if c == '"' && text[i] == '\\' {
					i++
				}
			}
		case c == '{' || c == '[':
			depth++
		case c == '}' || c == ']':
			if depth--; depth == 0 {
				return start + i + 1, true
			}
		}
		if c != ' ' && c != '\n' && c != '\r' && c != '\t' {
			previous = c
		}
	}
	return 0, false
}

// removeFromBlockList removes entries from a list that has each one on its own line after a dash.
func (f *studyFile) removeFromBlockList(l listRemoval) ([]textEdit, bool) {
	list := yamlField(l.parent, l.key)
	var edits []textEdit
	for _, i := range l.entries {
		start := f.lineStart(list.Content[i].Line)
		dash := indentation(f.content[start:])
		if f.content[start+dash] != '-' {
			return nil, false
		}
		// The entry ends after its last line that is indented further than its dash. Blank lines and
		// comments that follow it stay.
		end := f.nextLine(start)
		for next := end; next < len(f.content); next = f.nextLine(next) {
			indent := indentation(f.content[next:])
			if c := f.content[next+indent]; indent > dash && c != '\n' && c != '\r' {
				end = f.nextLine(next)
			} else if c != '\n' && c != '\r' && c != '#' {
				break
			}
		}
		edits = append(edits, textEdit{start: start, end: end})
	}
	if len(l.entries) == len(list.Content) {
		for i := 0; i < len(l.parent.Content); i += 2 {
			key := l.parent.Content[i]
			if key.Value != l.key {
				continue
			}
			start := f.offset(key)
			length, ok := scalarLength(string(f.content[start:]), key)
			if !ok || !bytes.HasPrefix(f.content[start+length:], []byte(":")) {
				return nil, false
			}
			edits = append(edits, textEdit{start: start + length + 1, end: start + length + 1, text: " []"})
		}
	}
	return edits, true
}

func (f *studyFile) nextLine(start int) int {
	if i := bytes.IndexByte(f.content[start:], '\n'); i >= 0 {
		return start + i + 1
	}
	return len(f.content)
}

// indentation returns the number of spaces at the start of text, at most one less than its length.
func indentation(text []byte) int {
	n := 0
	for n < len(text)-1 && text[n] == ' ' {
		n++
	}
	return n
}
