package analyzer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// readmeNames are the common README filenames tried in order.
var readmeNames = []string{
	"README.md",
	"README.MD",
	"Readme.md",
	"README.markdown",
	"README.txt",
	"README",
	"readme.md",
}

// maxReadmeBytes caps how much of the README is sent to the LLM. The README
// is project context, not the analyzed unit, so a smaller cap than the file
// content cap is enough.
const maxReadmeBytes = 8 * 1024

// ReadReadme returns the contents of the project README found at repoRoot, or
// "" when none exists. The contents are truncated to maxReadmeBytes.
func ReadReadme(repoRoot string) (string, error) {
	for _, name := range readmeNames {
		path := filepath.Join(repoRoot, name)
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("analyzer: read readme %s: %w", name, err)
		}
		if len(data) > maxReadmeBytes {
			data = data[:maxReadmeBytes]
		}
		return strings.TrimSpace(string(data)), nil
	}
	return "", nil
}
