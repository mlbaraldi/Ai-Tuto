package llm

import (
	"encoding/json"
	"fmt"
	"strings"

	"tuto/internal/types"
)

// PromptInput is the structured context from which the user prompt is built.
type PromptInput struct {
	Lang     string
	FilePath string
	Content  string
	Diff     string
	Readme   string
	Types    []types.TipCategory
}

// Response is the structured advice Tuto asks the LLM to produce.
type Response struct {
	Category types.TipCategory `json:"categoria"`
	Summary  string            `json:"resumo"`
	Detail   string            `json:"detalhe"`
}

// ErrBadResponse is returned when the LLM answer cannot be parsed or misses
// required fields.
type ErrBadResponse struct{ Reason string }

func (e ErrBadResponse) Error() string { return "llm: resposta inválida: " + e.Reason }

// SystemPrompt returns the system message describing Tuto's role. lang is a
// BCP-47 tag like "pt-BR".
func SystemPrompt(lang string) string {
	instruction := "Responda em " + lang + "."
	return fmt.Sprintf(`Você é o Tuto, um tutor sênior de programação embutido no terminal.
Você observa um repositório em tempo real e dá dicas curtas e acionáveis sobre o código que está sendo escrito.

Regras:
- Seja específico ao arquivo e ao diff fornecidos. Não dê conselhos genéricos.
- Priorize a dica de maior impacto. No máximo uma dica por chamada.
- Quando for seguro, sugira o código corrigido dentro de blocos de código.
- Se o código estiver bom, diga isso em uma frase e pare — não invente problemas.
- %s

Formato: responda APENAS com um objeto JSON sem formatação extra, com estas chaves:
- "categoria": uma de "boas_praticas", "seguranca", "performance", "bug", "arquitetura"
- "resumo": título curto da dica (máx. 10 palavras)
- "detalhe": explicação completa em texto simples, com código quando útil`, instruction)
}

// UserPrompt builds the user message from the analysis context.
func UserPrompt(in PromptInput) string {
	var b strings.Builder
	if in.Readme != "" {
		b.WriteString("Contexto do projeto (README):\n```markdown\n" + in.Readme + "\n```\n\n")
	}
	b.WriteString("Arquivo: " + in.FilePath + "\n")
	if in.Lang != "" {
		b.WriteString("Linguagem: " + in.Lang + "\n")
	}
	if len(in.Types) > 0 {
		labels := make([]string, 0, len(in.Types))
		for _, t := range in.Types {
			labels = append(labels, t.Label())
		}
		b.WriteString("Categorias de interesse: " + strings.Join(labels, ", ") + "\n")
	}
	if in.Diff != "" {
		b.WriteString("\nDiff git das mudanças:\n```diff\n" + in.Diff + "\n```\n")
	}
	b.WriteString("\nConteúdo atual do arquivo:\n```" + in.Lang + "\n" + in.Content + "\n```\n")
	return b.String()
}

// ParseResponse decodes the LLM's JSON answer into a structured Response.
func ParseResponse(raw string) (Response, error) {
	var r Response
	trimmed := stripCodeFence(raw)

	if err := json.Unmarshal([]byte(trimmed), &r); err != nil {
		return Response{}, ErrBadResponse{Reason: "JSON inválido"}
	}
	if !r.Category.IsValid() {
		return Response{}, ErrBadResponse{Reason: "categoria desconhecida: " + string(r.Category)}
	}
	if strings.TrimSpace(r.Summary) == "" || strings.TrimSpace(r.Detail) == "" {
		return Response{}, ErrBadResponse{Reason: "resumo ou detalhe vazio"}
	}
	r.Summary = strings.TrimSpace(r.Summary)
	r.Detail = strings.TrimSpace(r.Detail)
	return r, nil
}
