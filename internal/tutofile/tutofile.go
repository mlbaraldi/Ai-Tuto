// Package tutofile maintains the tuto.md tips file at the repository root.
// Every time a tip is generated, the current file is sent back to the LLM
// together with the new change context; the LLM decides which tips remain
// pertinent and the file is rewritten from the structured response.
package tutofile

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"tuto/internal/analyzer"
	"tuto/internal/llm"
	"tuto/internal/types"
)

const (
	// FileName is the tips file name at the repo root.
	FileName = "tuto.md"
	// maxTips caps how many tips the file holds.
	maxTips = 15
)

// Store serializes updates to the tuto.md file.
type Store struct {
	mu     sync.Mutex
	repo   string
	client *llm.Client
	lang   string
}

// New builds a Store for repoRoot using client for the pertinence pass.
func New(repoRoot string, client *llm.Client, lang string) *Store {
	return &Store{repo: repoRoot, client: client, lang: lang}
}

// Path returns the absolute tuto.md path.
func (s *Store) Path() string {
	return filepath.Join(s.repo, FileName)
}

// Refresh analyzes the current state, asks the LLM which tips are still
// pertinent, and rewrites tuto.md. tip is the newly generated tip for the
// changed file; when removing a file, pass tip=nil and removedFile set.
func (s *Store) Refresh(ctx context.Context, tip *types.Tip, removedFile string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, err := s.read()
	if err != nil {
		return err
	}

	input := llm.TutoFileInput{
		CurrentFile: current,
		Lang:        s.lang,
		NewTip:      tip,
		RemovedFile: removedFile,
	}
	if tip != nil {
		an, err := analyzer.Analyze(ctx, s.repo, tip.File)
		if err == nil {
			input.Diff = an.Diff
			input.FileContent = an.Content
		}
	}

	system, user := llm.BuildTutoFilePrompt(input)
	raw, err := s.client.Chat(ctx, system, user, 2)
	if err != nil {
		return fmt.Errorf("tutofile: pertinência: %w", err)
	}
	resp, err := llm.ParseTutoFileResponse(raw)
	if err != nil {
		return fmt.Errorf("tutofile: %w", err)
	}

	content := Marshal(resp.Tips)
	if err := os.WriteFile(s.Path(), []byte(content), 0o644); err != nil {
		return fmt.Errorf("tutofile: escrever %s: %w", s.Path(), err)
	}
	return nil
}

// read loads the current tuto.md contents, or "" when absent.
func (s *Store) read() (string, error) {
	data, err := os.ReadFile(s.Path())
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("tutofile: ler %s: %w", s.Path(), err)
	}
	return string(data), nil
}

// Marshal renders the tips as markdown.
func Marshal(tips []llm.TutoTip) string {
	if len(tips) > maxTips {
		tips = tips[:maxTips]
	}
	var b strings.Builder
	b.WriteString("# Tuto — dicas de implementação\n\n")
	b.WriteString("Arquivo mantido automaticamente pelo Tuto. Contém as dicas ainda pertinentes\n")
	b.WriteString("para o código atual deste repositório.\n\n")
	if len(tips) == 0 {
		b.WriteString("_Nenhuma dica pendente._\n")
		return b.String()
	}
	for i, tip := range tips {
		cat := types.TipCategory(tip.Category).Label()
		fmt.Fprintf(&b, "## %s — %s\n", tip.File, cat)
		fmt.Fprintf(&b, "\n**Resumo:** %s\n", tip.Summary)
		if tip.Detail != "" {
			fmt.Fprintf(&b, "\n%s\n", tip.Detail)
		}
		if i < len(tips)-1 {
			b.WriteString("\n---\n\n")
		}
	}
	return b.String()
}
