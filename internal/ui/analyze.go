package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"tuto/internal/analyzer"
	"tuto/internal/config"
	"tuto/internal/llm"
	"tuto/internal/tutofile"
	"tuto/internal/types"
)

// analyzeCmd runs the analysis pipeline (analyze file -> build prompt -> LLM)
// in a background goroutine and reports the result as tipMsg or analysisErrMsg.
func analyzeCmd(ctx context.Context, cfg config.Config, client *llm.Client, path string, categories []types.TipCategory) tea.Cmd {
	return func() tea.Msg {
		anCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()

		analysis, err := analyzer.Analyze(anCtx, cfg.Repo, path)
		if err != nil {
			return analysisErrMsg{path: path, err: err}
		}
		readme := ""
		if cfg.Readme {
			readme = analysis.Readme
		}
		system := llm.SystemPrompt(cfg.Language)
		user := llm.UserPrompt(llm.PromptInput{
			Lang:     analysis.Lang,
			FilePath: analysis.RelPath,
			Content:  analysis.Content,
			Diff:     analysis.Diff,
			Readme:   readme,
			Types:    categories,
		})
		raw, err := client.Chat(anCtx, system, user, 2)
		if err != nil {
			return analysisErrMsg{path: path, err: err}
		}
		resp, err := llm.ParseResponse(raw)
		if err != nil {
			return analysisErrMsg{path: path, err: err}
		}
		return tipMsg{tip: types.Tip{
			File:      analysis.RelPath,
			Lang:      analysis.Lang,
			Category:  resp.Category,
			Summary:   resp.Summary,
			Detail:    resp.Detail,
			CreatedAt: time.Now(),
		}}
	}
}

// tutoRefreshCmd asks the LLM to re-evaluate tuto.md pertinence and rewrites
// the file. tip is non-nil for a new tip; otherwise removedFile names a
// deleted file.
func tutoRefreshCmd(ctx context.Context, store *tutofile.Store, tip *types.Tip, removedFile string) tea.Cmd {
	return func() tea.Msg {
		if err := store.Refresh(ctx, tip, removedFile); err != nil {
			return tutoFileErrMsg{err: err}
		}
		return nil
	}
}
