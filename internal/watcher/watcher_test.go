package watcher

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.uber.org/goleak"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func Test_hasAllowedExt(t *testing.T) {
	// Given
	w := &Watcher{opts: Options{Extensions: []string{".go", ".ts"}}}

	// Then
	cases := []struct {
		path string
		want bool
	}{
		{"main.go", true},
		{"app.ts", true},
		{"main.py", false},
		{"README", false},
		{"x.go.txt", false},
	}
	for _, c := range cases {
		if got := w.hasAllowedExt(c.path); got != c.want {
			t.Errorf("hasAllowedExt(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func Test_excluded(t *testing.T) {
	// Given
	w := &Watcher{opts: Options{ExcludeDirs: []string{".git", "node_modules"}}}

	// Then
	cases := []struct {
		path string
		want bool
	}{
		{"main.go", false},
		{".git/config", true},
		{"node_modules/pkg/index.js", true},
		{"src/.gitkeep", false},
		{"src/app.go", false},
	}
	for _, c := range cases {
		if got := w.excluded(c.path); got != c.want {
			t.Errorf("excluded(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func Test_Watcher_debounces_and_emits_change(t *testing.T) {
	// Given
	dir := t.TempDir()
	w, err := New(dir, Options{Debounce: 50 * time.Millisecond, PollInterval: time.Hour})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = w.Run(ctx) }()

	// When — write twice quickly; only one debounced event should be emitted
	path := filepath.Join(dir, "main.go")
	if err := os.WriteFile(path, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	if err := os.WriteFile(path, []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Then — one event arrives with the file path
	select {
	case ch := <-w.Changes():
		if ch.Path != "main.go" {
			t.Errorf("Path = %q, want main.go", ch.Path)
		}
		if ch.Kind != "write" {
			t.Errorf("Kind = %q, want write", ch.Kind)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("nenhum evento emitido após debounce")
	}

	// Then — no second event for the same burst
	select {
	case extra := <-w.Changes():
		t.Fatalf("evento inesperado: %+v", extra)
	case <-time.After(200 * time.Millisecond):
	}
}

func Test_Watcher_extension_filter_drops_events(t *testing.T) {
	// Given — only .go files observed
	dir := t.TempDir()
	w, err := New(dir, Options{Debounce: 50 * time.Millisecond, PollInterval: time.Hour, Extensions: []string{".go"}})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = w.Run(ctx) }()

	// When — write a non-Go file
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# x"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Then — no event
	select {
	case extra := <-w.Changes():
		t.Fatalf("evento inesperado para arquivo filtrado: %+v", extra)
	case <-time.After(300 * time.Millisecond):
	}
}

func Test_Watcher_remove_emits_remove(t *testing.T) {
	// Given
	dir := t.TempDir()
	w, err := New(dir, Options{Debounce: 50 * time.Millisecond, PollInterval: time.Hour})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = w.Run(ctx) }()

	// When — create then remove
	path := filepath.Join(dir, "del.go")
	if err := os.WriteFile(path, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	// Then — a remove event arrives (write for create may or may not arrive)
	deadline := time.After(3 * time.Second)
	sawRemove := false
	for !sawRemove {
		select {
		case ch := <-w.Changes():
			if ch.Kind == "remove" {
				sawRemove = true
			}
		case <-deadline:
			t.Fatal("nenhum evento remove emitido")
		}
	}
}
