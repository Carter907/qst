package graph

import (
	"fmt"
	"strings"
)

// subjectsFormat is the format that added subjects.
const subjectsFormat = 4

// maxSubjects keeps subjects broad enough to group graphs by. Details belong in guide tags.
const maxSubjects = 3

// validateSubjects checks the optional subjects field. Any name is allowed.
func validateSubjects(config Manifest) error {
	if len(config.Subjects) == 0 {
		return nil
	}
	if config.Format < subjectsFormat {
		return fmt.Errorf("subjects need 'format: %d' in the manifest", subjectsFormat)
	}

	seen := make(map[string]bool, len(config.Subjects))
	for _, subject := range config.Subjects {
		name := strings.TrimSpace(subject)
		if name == "" {
			return fmt.Errorf("subjects contains a blank name")
		}
		// Names that differ only by case would be the same group of graphs.
		key := strings.ToLower(name)
		if seen[key] {
			return fmt.Errorf("subjects lists '%s' more than once", name)
		}
		seen[key] = true
	}
	if len(config.Subjects) > maxSubjects {
		return fmt.Errorf("subjects lists %d names, but a graph can have up to %d", len(config.Subjects), maxSubjects)
	}
	return nil
}
