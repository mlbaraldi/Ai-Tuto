package analyzer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test_ReadReadme_finds_readme_md(t *testing.T) {
	// Given
	dir := t.TempDir()
	content := "# Meu projeto\n\nUm serviço de pagamentos."
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	// When
	got, err := ReadReadme(dir)
	// Then
	if err != nil {
		t.Fatalf("ReadReadme() error = %v", err)
	}
	if got != content {
		t.Errorf("conteúdo = %q, want %q", got, content)
	}
}

func Test_ReadReadme_case_variants(t *testing.T) {
	// Given — "readme.md" minúsculo também deve ser encontrado
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readme.md"), []byte("conteudo"), 0o644); err != nil {
		t.Fatal(err)
	}

	// When
	got, err := ReadReadme(dir)
	// Then
	if err != nil {
		t.Fatalf("ReadReadme() error = %v", err)
	}
	if got != "conteudo" {
		t.Errorf("conteúdo = %q, want conteudo", got)
	}
}

func Test_ReadReadme_prefers_readme_md(t *testing.T) {
	// Given — both README and README.md; the .md should win
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("sem-extensao"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("com-extensao"), 0o644); err != nil {
		t.Fatal(err)
	}

	// When
	got, err := ReadReadme(dir)
	// Then
	if err != nil {
		t.Fatalf("ReadReadme() error = %v", err)
	}
	if got != "com-extensao" {
		t.Errorf("conteúdo = %q, want com-extensao (README.md deve ter prioridade)", got)
	}
}

func Test_ReadReadme_missing_returns_empty(t *testing.T) {
	// Given — empty dir
	dir := t.TempDir()

	// When
	got, err := ReadReadme(dir)
	// Then
	if err != nil {
		t.Fatalf("ReadReadme() error = %v", err)
	}
	if got != "" {
		t.Errorf("conteúdo = %q, want empty", got)
	}
}

func Test_ReadReadme_truncates(t *testing.T) {
	// Given — readme larger than the cap
	dir := t.TempDir()
	big := strings.Repeat("a", maxReadmeBytes+1024)
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(big), 0o644); err != nil {
		t.Fatal(err)
	}

	// When
	got, err := ReadReadme(dir)
	// Then
	if err != nil {
		t.Fatalf("ReadReadme() error = %v", err)
	}
	if len(got) > maxReadmeBytes {
		t.Errorf("len = %d, want <= %d", len(got), maxReadmeBytes)
	}
}

func Test_Analyze_includes_readme(t *testing.T) {
	// Given
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Proj"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main"), 0o644); err != nil {
		t.Fatal(err)
	}

	// When
	got, err := Analyze(t.Context(), dir, "main.go")
	// Then
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if got.Readme != "# Proj" {
		t.Errorf("Readme = %q, want # Proj", got.Readme)
	}
}
