package llm

import (
	"strings"
	"testing"

	"tuto/internal/types"
)

func Test_SystemPrompt_includes_language(t *testing.T) {
	// Given
	lang := "pt-BR"

	// When
	p := SystemPrompt(lang)

	// Then
	if !strings.Contains(p, lang) {
		t.Errorf("SystemPrompt() não inclui a língua %q", lang)
	}
	if !strings.Contains(p, "categoria") {
		t.Errorf("SystemPrompt() não menciona a chave categoria")
	}
}

func Test_UserPrompt_includes_file_and_content(t *testing.T) {
	// Given
	in := PromptInput{
		Lang:     "Go",
		FilePath: "internal/x/x.go",
		Content:  "package x",
		Diff:     "@@ -1 +1 @@\n-package y\n+package x",
		Types:    []types.TipCategory{types.CategorySecurity, types.CategoryBug},
	}

	// When
	p := UserPrompt(in)

	// Then
	for _, want := range []string{"internal/x/x.go", "Go", "package x", "Segurança", "Correção de bugs"} {
		if !strings.Contains(p, want) {
			t.Errorf("UserPrompt() não inclui %q", want)
		}
	}
}

func Test_UserPrompt_empty_types_omits_category_line(t *testing.T) {
	// Given
	in := PromptInput{FilePath: "a.go", Content: "code"}

	// When
	p := UserPrompt(in)

	// Then
	if strings.Contains(p, "Categorias de interesse") {
		t.Errorf("UserPrompt() com Types vazio deve omitir a linha de categorias")
	}
}

func Test_ParseResponse_valid_json(t *testing.T) {
	// Given
	raw := `{"categoria":"seguranca","resumo":"Evite SQL injection","detalhe":"Use prepared statements."}`

	// When
	got, err := ParseResponse(raw)
	// Then
	if err != nil {
		t.Fatalf("ParseResponse() error = %v", err)
	}
	if got.Category != types.CategorySecurity {
		t.Errorf("Category = %q, want %q", got.Category, types.CategorySecurity)
	}
	if got.Summary != "Evite SQL injection" {
		t.Errorf("Summary = %q", got.Summary)
	}
	if got.Detail != "Use prepared statements." {
		t.Errorf("Detail = %q", got.Detail)
	}
}

func Test_ParseResponse_strips_code_fence(t *testing.T) {
	// Given
	raw := "```json\n{\"categoria\":\"bug\",\"resumo\":\"Nil pointer\",\"detalhe\":\"Cheque antes de deref.\"}\n```"

	// When
	got, err := ParseResponse(raw)
	// Then
	if err != nil {
		t.Fatalf("ParseResponse() error = %v", err)
	}
	if got.Category != types.CategoryBug {
		t.Errorf("Category = %q, want bug", got.Category)
	}
}

func Test_ParseResponse_rejects_invalid_json(t *testing.T) {
	// Given
	raw := "isto não é json"

	// When
	_, err := ParseResponse(raw)

	// Then
	if err == nil {
		t.Fatal("ParseResponse() error = nil, want error")
	}
}

func Test_ParseResponse_rejects_unknown_category(t *testing.T) {
	// Given
	raw := `{"categoria":"futurismo","resumo":"x","detalhe":"y"}`

	// When
	_, err := ParseResponse(raw)

	// Then
	if err == nil {
		t.Fatal("ParseResponse() error = nil, want error")
	}
}

func Test_ParseResponse_rejects_empty_fields(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{"vazio resumo", `{"categoria":"bug","resumo":"","detalhe":"y"}`},
		{"vazio detalhe", `{"categoria":"bug","resumo":"x","detalhe":"  "}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// When
			_, err := ParseResponse(tt.raw)

			// Then
			if err == nil {
				t.Fatalf("ParseResponse(%q) error = nil, want error", tt.raw)
			}
		})
	}
}
