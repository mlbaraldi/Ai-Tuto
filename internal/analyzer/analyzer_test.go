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
		{"config.json", "JSON"},
		{"config.yaml", "YAML"},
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
	tests := []string{"file.xyz", "README", "noext", ".hidden", "archive.tar.gz"}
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
