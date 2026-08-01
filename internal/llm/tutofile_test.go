package llm

import (
	"strings"
	"testing"

	"tuto/internal/types"
)

func Test_BuildTutoFilePrompt_includes_current_file_and_new_tip(t *testing.T) {
	// Given
	in := TutoFileInput{
		CurrentFile: "# Tuto — dicas antigas",
		Lang:        "pt-BR",
		NewTip: &types.Tip{
			File:     "src/x.go",
			Category: types.CategorySecurity,
			Summary:  "Evite injeção",
			Detail:   "Use prepared statements",
		},
		Diff: "@@ -1 +1 @@\n-old\n+new",
	}

	// When
	system, user := BuildTutoFilePrompt(in)

	// Then
	for _, want := range []string{"dicas antigas", "src/x.go", "Evite injeção", "Use prepared statements", "pt-BR"} {
		if !strings.Contains(system+user, want) {
			t.Errorf("prompt não inclui %q", want)
		}
	}
	if !strings.Contains(user, "Diff da mudança") {
		t.Errorf("user prompt deve incluir o diff")
	}
}

func Test_BuildTutoFilePrompt_removal_path(t *testing.T) {
	// Given
	in := TutoFileInput{
		Lang:        "en-US",
		RemovedFile: "deleted.go",
	}

	// When
	_, user := BuildTutoFilePrompt(in)

	// Then
	if !strings.Contains(user, "deleted.go") {
		t.Errorf("user prompt deve mencionar o arquivo removido")
	}
}

func Test_ParseTutoFileResponse_valid(t *testing.T) {
	// Given
	raw := `{"dicas":[
		{"arquivo":"a.go","categoria":"bug","resumo":"fix","detalhe":"d1"},
		{"arquivo":"b.ts","categoria":"seguranca","resumo":"sec","detalhe":"d2"}
	]}`

	// When
	got, err := ParseTutoFileResponse(raw)
	// Then
	if err != nil {
		t.Fatalf("ParseTutoFileResponse() error = %v", err)
	}
	if len(got.Tips) != 2 {
		t.Fatalf("len(Tips) = %d, want 2", len(got.Tips))
	}
	if got.Tips[0].Category != string(types.CategoryBug) {
		t.Errorf("Category[0] = %q, want bug", got.Tips[0].Category)
	}
	if got.Tips[1].Category != string(types.CategorySecurity) {
		t.Errorf("Category[1] = %q, want seguranca", got.Tips[1].Category)
	}
}

func Test_ParseTutoFileResponse_strips_fence_and_drops_invalid(t *testing.T) {
	// Given — fence + one valid + one unknown category + one empty file
	raw := "```json\n{\"dicas\":[" +
		"{\"arquivo\":\"a.go\",\"categoria\":\"bug\",\"resumo\":\"s\",\"detalhe\":\"d\"}," +
		"{\"arquivo\":\"b.go\",\"categoria\":\"futurismo\",\"resumo\":\"s\",\"detalhe\":\"d\"}," +
		"{\"arquivo\":\"\",\"categoria\":\"bug\",\"resumo\":\"s\",\"detalhe\":\"d\"}" +
		"]}\n```"

	// When
	got, err := ParseTutoFileResponse(raw)
	// Then
	if err != nil {
		t.Fatalf("ParseTutoFileResponse() error = %v", err)
	}
	if len(got.Tips) != 1 {
		t.Errorf("len(Tips) = %d, want 1 (inválidas descartadas)", len(got.Tips))
	}
}

func Test_ParseTutoFileResponse_invalid_json(t *testing.T) {
	// When
	_, err := ParseTutoFileResponse("não é json")

	// Then
	if err == nil {
		t.Fatal("ParseTutoFileResponse() error = nil, want error")
	}
}
