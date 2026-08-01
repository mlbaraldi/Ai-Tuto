package llm

import (
	"encoding/json"
	"fmt"
	"strings"

	"tuto/internal/types"
)

// TutoFileInput is the context needed to ask the LLM which tips still apply
// after a change.
type TutoFileInput struct {
	CurrentFile string // existing tuto.md contents ("" when absent)
	Lang        string // BCP-47 tag for the response language
	// NewTip is the freshly generated tip for the changed file. When the
	// change is a removal, NewTip is nil and RemovedFile is set.
	NewTip      *types.Tip
	RemovedFile string
	Diff        string
	FileContent string
}

// TutoTip is one tip entry as serialized inside the tuto.md file.
type TutoTip struct {
	File     string `json:"arquivo"`
	Category string `json:"categoria"`
	Summary  string `json:"resumo"`
	Detail   string `json:"detalhe"`
}

// TutoFileResponse is the JSON shape the LLM returns for the pertinence pass.
type TutoFileResponse struct {
	Tips []TutoTip `json:"dicas"`
}

// BuildTutoFilePrompt returns the system and user messages for the pertinence
// pass: given the current tuto.md, the change context and the new tip, the LLM
// returns the updated list of still-relevant tips.
func BuildTutoFilePrompt(in TutoFileInput) (system, user string) {
	system = fmt.Sprintf(`Você é o Tuto, um tutor sênior de programação que mantém o arquivo tuto.md de um repositório, contendo as dicas de implementação ainda pertinentes.

O usuário fez uma mudança no código. Compare as dicas atuais do tuto.md com o novo estado do código e produza a lista ATUALIZADA de dicas que ainda se aplicam.

Regras:
- Remova dicas que não se aplicam mais (bug corrigido, código refatorado, arquivo apagado).
- Adicione a nova dica gerada, quando houver.
- Mantenha as dicas de outros arquivos que continuam válidas, sem alterar seu texto.
- Se a mudança for a remoção de um arquivo, remova todas as dicas daquele arquivo.
- No máximo 15 dicas no total. Ordenadas do mais recente para o mais antigo.

Responda em %s.

Formato: responda APENAS com um objeto JSON sem formatação extra:
{"dicas":[{"arquivo":"caminho/do/arquivo","categoria":"boas_praticas|seguranca|performance|bug|arquitetura","resumo":"título curto","detalhe":"explicação completa, com código quando útil"}]}`,
		in.Lang)

	var b strings.Builder
	if in.CurrentFile != "" {
		b.WriteString("Conteúdo atual do tuto.md:\n```markdown\n" + in.CurrentFile + "\n```\n\n")
	} else {
		b.WriteString("O arquivo tuto.md ainda não existe.\n\n")
	}

	if in.NewTip != nil {
		b.WriteString("Nova dica gerada para a mudança:\n")
		b.WriteString("- arquivo: " + in.NewTip.File + "\n")
		b.WriteString("- categoria: " + string(in.NewTip.Category) + "\n")
		b.WriteString("- resumo: " + in.NewTip.Summary + "\n")
		b.WriteString("- detalhe: " + in.NewTip.Detail + "\n\n")
	} else if in.RemovedFile != "" {
		b.WriteString("Arquivo removido: " + in.RemovedFile + "\n\n")
	}

	if in.Diff != "" {
		b.WriteString("Diff da mudança:\n```diff\n" + in.Diff + "\n```\n\n")
	}
	if in.FileContent != "" {
		b.WriteString("Conteúdo atual do arquivo:\n```\n" + in.FileContent + "\n```\n")
	}

	b.WriteString("\nProduza a lista atualizada de dicas ainda pertinentes.")
	return system, b.String()
}

// ParseTutoFileResponse decodes the LLM's JSON answer for the pertinence pass.
func ParseTutoFileResponse(raw string) (TutoFileResponse, error) {
	var r TutoFileResponse
	trimmed := stripCodeFence(raw)
	if err := json.Unmarshal([]byte(trimmed), &r); err != nil {
		return TutoFileResponse{}, ErrBadResponse{Reason: "JSON inválido na resposta do tuto.md"}
	}
	valid := r.Tips[:0]
	for _, tip := range r.Tips {
		cat := types.TipCategory(tip.Category)
		if !cat.IsValid() {
			continue
		}
		if strings.TrimSpace(tip.File) == "" || strings.TrimSpace(tip.Summary) == "" {
			continue
		}
		tip.File = strings.TrimSpace(tip.File)
		tip.Summary = strings.TrimSpace(tip.Summary)
		tip.Detail = strings.TrimSpace(tip.Detail)
		tip.Category = string(cat)
		valid = append(valid, tip)
	}
	r.Tips = valid
	return r, nil
}

func stripCodeFence(raw string) string {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	return strings.TrimSpace(trimmed)
}
