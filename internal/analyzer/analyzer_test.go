package analyzer

import "testing"

func Test_DetectLanguage_known_extensions(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"main.go", "Go"},
		{"app.ts", "TypeScript"},
		{"App.tsx", "TypeScript"},
		{"server.js", "JavaScript"},
		{"api.py", "Python"},
		{"lib.rs", "Rust"},
		{"Main.java", "Java"},
		{"script.rb", "Ruby"},
		{"index.php", "PHP"},
		{"main.c", "C"},
		{"main.cpp", "C++"},
		{"Program.cs", "C#"},
		{"App.swift", "Swift"},
		{"Main.kt", "Kotlin"},
		{"deploy.sh", "Shell"},
		{"query.sql", "SQL"},
		{"index.html", "HTML"},
		{"style.css", "CSS"},
		{"Dockerfile", "Dockerfile"},
		{"main.tf", "Terraform"},
		{"service.proto", "Protobuf"},
		{"init.lua", "Lua"},
		{"script.dart", "Dart"},
		{"mix.exs", "Elixir"},
		{"main.hs", "Haskell"},
		{"Main.scala", "Scala"},
		{"core.clj", "Clojure"},
		{"main.zig", "Zig"},
		{"App.vue", "Vue"},
		{"App.svelte", "Svelte"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			// When
			got := DetectLanguage(tt.path)

			// Then
			if got != tt.want {
				t.Errorf("DetectLanguage(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func Test_DetectLanguage_unknown_returns_empty(t *testing.T) {
	tests := []string{"file.xyz", "README", "noext", ".hidden", "archive.tar.gz", "config.json", "config.yaml", "config.toml", "docs.md"}
	for _, path := range tests {
		t.Run(path, func(t *testing.T) {
			// When
			got := DetectLanguage(path)

			// Then
			if got != "" {
				t.Errorf("DetectLanguage(%q) = %q, want empty", path, got)
			}
		})
	}
}

func Test_CodeExtensions_covers_common_languages_and_is_sorted(t *testing.T) {
	// When
	exts := CodeExtensions()

	// Then — cobre as extensões esperadas
	for _, want := range []string{".go", ".ts", ".js", ".py", ".rs", ".java", ".cpp", ".css", ".sql"} {
		found := false
		for _, ext := range exts {
			if ext == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("CodeExtensions() não inclui %q", want)
		}
	}
	// e está ordenada
	for i := 1; i < len(exts); i++ {
		if exts[i-1] > exts[i] {
			t.Fatalf("CodeExtensions() não está ordenada em %q > %q", exts[i-1], exts[i])
		}
	}
}
