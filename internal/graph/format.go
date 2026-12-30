package graph

import (
	"errors"
	"fmt"
	"os"

	yaml "gopkg.in/yaml.v3"
)

// SupportedFormat is the newest manifest format this version can read. Raise it when an
// older version would reject, misread or erase something in a graph that uses the new format.
const SupportedFormat = 4

// newGraphFormat is the format written to new graphs. It is the oldest one that covers what a
// new manifest contains, so that older versions can still open the graph.
const newGraphFormat = 1

// checkFormat returns an error if a manifest declares an invalid format or one that is too new.
// It looks at nothing else, because a newer format may have changed the other fields. A manifest
// that isn't valid YAML passes, and is left for the full parse to report.
func checkFormat(content []byte) error {
	var header struct {
		Format yaml.Node `yaml:"format"`
	}
	if err := yaml.Unmarshal(content, &header); err != nil || header.Format.IsZero() {
		return nil
	}

	var format int
	if header.Format.Tag != "!!int" || header.Format.Decode(&format) != nil || format < 1 {
		return fmt.Errorf("invalid format in manifest: must be a whole number, 1 or higher")
	}
	if format > SupportedFormat {
		return fmt.Errorf("this graph uses format %d, but this version of qst supports up to format %d. Update qst to open it", format, SupportedFormat)
	}
	return nil
}

// checkGraphFormat checks the manifest in dirPath, if there is one.
func checkGraphFormat(dirPath string) error {
	content, err := readManifest(dirPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return checkFormat(content)
}
