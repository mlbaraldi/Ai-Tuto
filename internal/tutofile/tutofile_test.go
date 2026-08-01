package tutofile

import (
	"strings"
	"testing"

	"tuto/internal/llm"
	"tuto/internal/types"
)

func Test_Marshal_single_tip(t *testing.T) {
	// Given
	tips := []llm.TutoTip{{
		File:     "src/app.ts",
		Category: string(types.CategorySecurity),
		Summary:  "Não hardcode credenciais",
		Detail:   "Use variáveis de ambiente.",
	}}

	// When
	got := Marshal(tips)

	// Then
	for _, want := range []string{"# Tuto", "src/app.ts", "Segurança", "Não hardcode credenciais", "Use variáveis de ambiente."} {
		if !strings.Contains(got, want) {
			t.Errorf("Marshal() não inclui %q", want)
		}
	}
}

func Test_Marshal_empty_returns_placeholder(t *testing.T) {
	// When
	got := Marshal(nil)

	// Then
	if !strings.Contains(got, "Nenhuma dica pendente") {
		t.Errorf("Marshal(nil) deveria indicar lista vazia, got: %q", got)
	}
}

func Test_Marshal_caps_at_maxTips(t *testing.T) {
	// Given
	tips := make([]llm.TutoTip, maxTips+10)
	for i := range tips {
		tips[i] = llm.TutoTip{File: "f", Category: "bug", Summary: "s", Detail: "d"}
	}

	// When
	got := Marshal(tips)

	// Then
	if n := strings.Count(got, "## "); n != maxTips {
		t.Errorf("numero de dicas = %d, want %d", n, maxTips)
	}
}

func Test_Marshal_orders_and_separates(t *testing.T) {
	// Given
	tips := []llm.TutoTip{
		{File: "a.go", Category: "bug", Summary: "s1"},
		{File: "b.go", Category: "bug", Summary: "s2"},
	}

	// When
	got := Marshal(tips)

	// Then
	if strings.Count(got, "---") != 1 {
		t.Errorf("deve haver um separador entre as duas dicas, got: %q", got)
	}
	ia, ib := strings.Index(got, "a.go"), strings.Index(got, "b.go")
	if ia == -1 || ib == -1 || ia > ib {
		t.Errorf("ordem das dicas deve preservar a entrada (a.go antes de b.go)")
	}
}
