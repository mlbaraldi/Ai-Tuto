// Package analyzer collects the local context (file contents, git diff,
// detected language) Tuto sends to the LLM.
package analyzer

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"tuto/internal/types"
)

// Analyze reads the file at path (relative to repo root) and produces an
// Analysis with contents, language and the uncommitted git diff for that file.
// When the repo is not under git, Diff is "".
func Analyze(ctx context.Context, repoRoot, path string) (types.Analysis, error) {
	abs := path
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(repoRoot, path)
	}

	content, err := os.ReadFile(abs)
	if err != nil {
		return types.Analysis{}, fmt.Errorf("analyzer: read %s: %w", path, err)
	}
	if len(content) > maxContentBytes {
		content = content[:maxContentBytes]
	}

	rel, err := filepath.Rel(repoRoot, abs)
	if err != nil {
		rel = path
	}

	diff, err := gitDiff(ctx, repoRoot, rel)
	if err != nil {
		// Without git (or on diff failure) analysis still proceeds; only the
		// diff context is missing.
		diff = ""
	}

	readme, err := ReadReadme(repoRoot)
	if err != nil {
		// A missing/unreadable README must not fail the analysis.
		readme = ""
	}

	return types.Analysis{
		Path:    abs,
		RelPath: filepath.ToSlash(rel),
		Lang:    DetectLanguage(rel),
		Content: string(content),
		Diff:    diff,
		Readme:  readme,
	}, nil
}

// maxContentBytes caps how much of a file is sent to the LLM.
const maxContentBytes = 64 * 1024

func gitDiff(ctx context.Context, repoRoot, rel string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", repoRoot, "diff", "--", rel)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		if len(bytes.TrimSpace(errBuf.Bytes())) == 0 {
			return "", fmt.Errorf("git diff: %w", err)
		}
		return "", fmt.Errorf("git diff: %w: %s", err, strings.TrimSpace(errBuf.String()))
	}
	return out.String(), nil
}

// codeExtensions maps lowercase file extensions to their display language
// name. Only true code files are watched; data/config/documentation formats
// (json, yaml, toml, markdown) are deliberately excluded.
var codeExtensions = map[string]string{
	".go": "Go", ".ts": "TypeScript", ".tsx": "TypeScript", ".mts": "TypeScript", ".cts": "TypeScript",
	".js": "JavaScript", ".jsx": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript",
	".py": "Python", ".pyi": "Python",
	".rs": "Rust", ".java": "Java", ".rb": "Ruby", ".php": "PHP",
	".c": "C", ".h": "C (header)",
	".cpp": "C++", ".cc": "C++", ".cxx": "C++", ".hpp": "C++", ".hh": "C++", ".hxx": "C++",
	".cs": "C#", ".swift": "Swift", ".kt": "Kotlin", ".kts": "Kotlin",
	".sh": "Shell", ".bash": "Shell", ".zsh": "Shell",
	".sql": "SQL", ".html": "HTML", ".htm": "HTML",
	".css": "CSS", ".scss": "CSS", ".sass": "CSS", ".less": "CSS",
	".dockerfile": "Dockerfile",
	".tf":         "Terraform", ".proto": "Protobuf",
	".lua": "Lua", ".r": "R", ".dart": "Dart",
	".ex": "Elixir", ".exs": "Elixir", ".erl": "Erlang", ".hs": "Haskell",
	".scala": "Scala", ".clj": "Clojure", ".cljs": "Clojure", ".zig": "Zig",
	".vue": "Vue", ".svelte": "Svelte",
}

// CodeExtensions returns the sorted list of file extensions Tuto treats as
// code. The caller should not mutate the returned slice.
func CodeExtensions() []string {
	exts := make([]string, 0, len(codeExtensions))
	for ext := range codeExtensions {
		exts = append(exts, ext)
	}
	sort.Strings(exts)
	return exts
}

// DetectLanguage maps a file path to a display name for the LLM prompt.
func DetectLanguage(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	if lang, ok := codeExtensions[ext]; ok {
		return lang
	}
	base := strings.ToLower(filepath.Base(path))
	if base == "dockerfile" {
		return "Dockerfile"
	}
	return ""
}
