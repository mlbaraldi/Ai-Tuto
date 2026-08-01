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

// DetectLanguage maps a file path to a display name for the LLM prompt.
func DetectLanguage(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".go":
		return "Go"
	case ".ts", ".tsx", ".mts", ".cts":
		return "TypeScript"
	case ".js", ".jsx", ".mjs", ".cjs":
		return "JavaScript"
	case ".py", ".pyi":
		return "Python"
	case ".rs":
		return "Rust"
	case ".java":
		return "Java"
	case ".rb":
		return "Ruby"
	case ".php":
		return "PHP"
	case ".c":
		return "C"
	case ".h":
		return "C (header)"
	case ".cpp", ".cc", ".cxx", ".hpp", ".hh", ".hxx":
		return "C++"
	case ".cs":
		return "C#"
	case ".swift":
		return "Swift"
	case ".kt", ".kts":
		return "Kotlin"
	case ".sh", ".bash", ".zsh":
		return "Shell"
	case ".sql":
		return "SQL"
	case ".html", ".htm":
		return "HTML"
	case ".css", ".scss", ".sass", ".less":
		return "CSS"
	case ".json":
		return "JSON"
	case ".yaml", ".yml":
		return "YAML"
	case ".toml":
		return "TOML"
	case ".md", ".markdown":
		return "Markdown"
	case ".dockerfile":
		return "Dockerfile"
	case ".tf":
		return "Terraform"
	case ".proto":
		return "Protobuf"
	case ".lua":
		return "Lua"
	case ".r":
		return "R"
	case ".dart":
		return "Dart"
	case ".ex", ".exs":
		return "Elixir"
	case ".erl":
		return "Erlang"
	case ".hs":
		return "Haskell"
	case ".scala":
		return "Scala"
	case ".clj", ".cljs":
		return "Clojure"
	case ".zig":
		return "Zig"
	case ".vue":
		return "Vue"
	case ".svelte":
		return "Svelte"
	default:
		base := strings.ToLower(filepath.Base(path))
		if base == "dockerfile" {
			return "Dockerfile"
		}
		return ""
	}
}
