package analyzer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func Test_Analyze_reads_content_and_language(t *testing.T) {
	// Given
	dir := t.TempDir()
	path := filepath.Join(dir, "main.go")
	content := "package main\n\nfunc main() {}\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	// When
	got, err := Analyze(context.Background(), dir, "main.go")
	// Then
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if got.Content != content {
		t.Errorf("Content = %q, want %q", got.Content, content)
	}
	if got.Lang != "Go" {
		t.Errorf("Lang = %q, want Go", got.Lang)
	}
	if got.RelPath != "main.go" {
		t.Errorf("RelPath = %q, want main.go", got.RelPath)
	}
}

func Test_Analyze_missing_file_returns_error(t *testing.T) {
	// Given
	dir := t.TempDir()

	// When
	_, err := Analyze(context.Background(), dir, "nope.go")

	// Then
	if err == nil {
		t.Fatal("Analyze() error = nil, want error")
	}
}

func Test_Analyze_nested_path_uses_relpath(t *testing.T) {
	// Given
	dir := t.TempDir()
	sub := filepath.Join(dir, "pkg")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(sub, "util.ts")
	if err := os.WriteFile(path, []byte("export const x = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// When
	got, err := Analyze(context.Background(), dir, filepath.Join("pkg", "util.ts"))
	// Then
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if got.RelPath != "pkg/util.ts" {
		t.Errorf("RelPath = %q, want pkg/util.ts", got.RelPath)
	}
	if got.Lang != "TypeScript" {
		t.Errorf("Lang = %q, want TypeScript", got.Lang)
	}
}
