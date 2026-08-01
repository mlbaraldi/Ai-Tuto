// Package cmd wires CLI flags, configuration, the watcher, the LLM client and
// the TUI into the tuto binary.
package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"tuto/internal/analyzer"
	"tuto/internal/config"
	"tuto/internal/llm"
	"tuto/internal/ui"
	"tuto/internal/watcher"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
)

const (
	defaultTimeout = 2 * time.Minute
	version        = "0.1.0"
)

// NewRoot returns the tuto root command.
func NewRoot() *cobra.Command {
	ov := config.Overrides{}
	var (
		configFile  string
		model       string
		language    string
		baseURL     string
		poll        time.Duration
		debounce    time.Duration
		tipTypes    string
		tutoFile    string
		readme      bool
		oneShotFile string
	)

	root := &cobra.Command{
		Use:   "tuto [repo]",
		Short: "Tuto — um tutor de código que observa o repositório e dá dicas de implementação",
		Long: `Tuto observa um repositório git em tempo real (fsnotify + polling) e,
ao detectar mudanças, consulta um LLM e mostra dicas de boas práticas,
segurança, performance, correção e arquitetura.

Rode dentro de uma pane do tmux e deixe o Tuto no canto enquanto programa.`,
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				ov.Repo = &args[0]
			}
			if configFile != "" {
				ov.ConfigFile = &configFile
			}
			if model != "" {
				ov.Model = &model
			}
			if language != "" {
				ov.Language = &language
			}
			if baseURL != "" {
				ov.BaseURL = &baseURL
			}
			if poll != 0 {
				ov.Poll = &poll
			}
			if debounce != 0 {
				ov.Debounce = &debounce
			}
			if tipTypes != "" {
				ov.TipTypes = &tipTypes
			}
			if tutoFile != "" {
				ov.TutoFile = &tutoFile
			}
			if cmd.Flags().Changed("readme") {
				ov.Readme = &readme
			}
			return run(ov, oneShotFile)
		},
	}

	flags := root.Flags()
	flags.StringVarP(&configFile, "config", "c", "", "caminho do arquivo de config TOML")
	flags.StringVarP(&model, "model", "m", "", "modelo LLM (default: deepseek-v4-flash)")
	flags.StringVarP(&language, "lang", "l", "", "idioma das dicas (ex.: pt-BR, en-US)")
	flags.StringVar(&baseURL, "base-url", "", "endpoint base da API OpenAI-compatible")
	flags.DurationVar(&poll, "poll", 0, "intervalo de polling (default: 30s)")
	flags.DurationVar(&debounce, "debounce", 0, "tempo de debounce (default: 5s)")
	flags.StringVar(&tipTypes, "tip-types", "", "categorias separadas por vírgula; vazio = todas")
	flags.StringVar(&tutoFile, "tuto-file", "", "arquivo de dicas na raiz do repo (vazio desabilita)")
	flags.BoolVar(&readme, "readme", true, "enviar o README do projeto como contexto")
	flags.StringVarP(&oneShotFile, "file", "f", "", "analisa um arquivo e imprime a dica, sem TUI")
	return root
}

// run builds the pipeline and either runs the TUI or a single analysis.
func run(ov config.Overrides, oneShotFile string) error {
	cfg, err := config.Load(ov)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client := llm.New(cfg.BaseURL, cfg.APIKey, cfg.Model, defaultTimeout)

	if oneShotFile != "" {
		return runOneShot(ctx, cfg, client, oneShotFile)
	}

	w, err := watcher.New(cfg.Repo, watcher.Options{
		PollInterval:      cfg.PollInterval,
		Debounce:          cfg.Debounce,
		ExcludeDirs:       []string{".git", "node_modules", "vendor", "dist", "build", ".cache"},
		ExcludeFiles:      []string{config.DefaultTutoFile},
		Extensions:        nil, // observe all files; language detected later
		IgnoreUnknownLang: false,
	})
	if err != nil {
		return err
	}

	model := ui.New(cfg, client, w)
	program := tea.NewProgram(model)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := w.Run(ctx); err != nil && ctx.Err() == nil {
			program.Send(ui.WatcherErrMsg{Err: fmt.Errorf("watcher: %w", err)})
		}
	}()

	if _, err := program.Run(); err != nil {
		return fmt.Errorf("tui: %w", err)
	}
	stop() // cancel the signal context so the watcher goroutine exits
	wg.Wait()
	return nil
}

// runOneShot analyzes a single file and prints the tip to stdout.
func runOneShot(ctx context.Context, cfg config.Config, client *llm.Client, file string) error {
	anCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	analysis, err := analyzer.Analyze(anCtx, cfg.Repo, file)
	if err != nil {
		return err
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
		Types:    cfg.TipTypes,
	})
	raw, err := client.Chat(anCtx, system, user, 2)
	if err != nil {
		return err
	}
	resp, err := llm.ParseResponse(raw)
	if err != nil {
		return err
	}
	fmt.Printf("[%s] %s\n\n%s\n", resp.Category, resp.Summary, resp.Detail)
	return nil
}
