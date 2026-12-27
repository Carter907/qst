package graph

import (
	"fmt"
	"strings"
)

// creditsFormat is the format that added authors and license.
const creditsFormat = 2

// License describes a manifest license for display. URL is empty for a license qst doesn't know.
type License struct {
	Name string
	URL  string
}

// knownLicenses maps lowercase SPDX IDs to the Creative Commons licenses.
var knownLicenses = map[string]License{
	"cc0-1.0":         {"CC0 1.0", "https://creativecommons.org/publicdomain/zero/1.0/"},
	"cc-by-4.0":       {"CC BY 4.0", "https://creativecommons.org/licenses/by/4.0/"},
	"cc-by-sa-4.0":    {"CC BY-SA 4.0", "https://creativecommons.org/licenses/by-sa/4.0/"},
	"cc-by-nd-4.0":    {"CC BY-ND 4.0", "https://creativecommons.org/licenses/by-nd/4.0/"},
	"cc-by-nc-4.0":    {"CC BY-NC 4.0", "https://creativecommons.org/licenses/by-nc/4.0/"},
	"cc-by-nc-sa-4.0": {"CC BY-NC-SA 4.0", "https://creativecommons.org/licenses/by-nc-sa/4.0/"},
	"cc-by-nc-nd-4.0": {"CC BY-NC-ND 4.0", "https://creativecommons.org/licenses/by-nc-nd/4.0/"},
}

// ResolveLicense returns the name and link for a manifest license. Unknown text is its own name.
func ResolveLicense(license string) License {
	license = strings.TrimSpace(license)
	if known, ok := knownLicenses[strings.ToLower(license)]; ok {
		return known
	}
	return License{Name: license}
}

// validateCredits checks the optional authors and license fields.
func validateCredits(config Manifest) error {
	if len(config.Authors) == 0 && config.License == "" {
		return nil
	}
	if config.Format < creditsFormat {
		return fmt.Errorf("authors and license need 'format: %d' in the manifest", creditsFormat)
	}

	seen := make(map[string]bool, len(config.Authors))
	for _, author := range config.Authors {
		name := strings.TrimSpace(author)
		if name == "" {
			return fmt.Errorf("authors contains a blank name")
		}
		if seen[name] {
			return fmt.Errorf("authors lists '%s' more than once", name)
		}
		seen[name] = true
	}
	if config.License != "" && strings.TrimSpace(config.License) == "" {
		return fmt.Errorf("license is blank")
	}
	return nil
}
