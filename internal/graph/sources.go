package graph

import (
	"fmt"
	"net/url"
	"strings"
)

// sourcesFormat is the format that added sources.
const sourcesFormat = 3

// Source is a work that a graph is based on, such as a book or a website.
type Source struct {
	Title string `yaml:"title"`
	By    string `yaml:"by,omitempty"`
	URL   string `yaml:"url,omitempty"`
	Note  string `yaml:"note,omitempty"`
}

// validateSources checks the optional sources field.
func validateSources(config Manifest) error {
	if len(config.Sources) == 0 {
		return nil
	}
	if config.Format < sourcesFormat {
		return fmt.Errorf("sources need 'format: %d' in the manifest", sourcesFormat)
	}

	seen := make(map[string]bool, len(config.Sources))
	for i, source := range config.Sources {
		title := strings.TrimSpace(source.Title)
		if title == "" {
			return fmt.Errorf("source %d has no title", i+1)
		}
		if seen[title] {
			return fmt.Errorf("sources lists '%s' more than once", title)
		}
		seen[title] = true
		if source.URL != "" && !isWebURL(source.URL) {
			return fmt.Errorf("source '%s' has an invalid url '%s': it must start with http:// or https://", title, source.URL)
		}
	}
	return nil
}

// isWebURL reports whether text is a complete web address. Sites turn it into a link, so other
// schemes, such as javascript:, aren't safe.
func isWebURL(text string) bool {
	parsed, err := url.Parse(strings.TrimSpace(text))
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Hostname() != ""
}
