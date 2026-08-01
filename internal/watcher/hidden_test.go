package watcher

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// startWatcher runs the watcher and waits for the initial snapshot to finish,
// so subsequent file writes are guaranteed to be observed via fsnotify.
func startWatcher(t *testing.T, w *Watcher) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		_ = w.Run(ctx)
		close(done)
	}()
	// fsnotify registers the recursive watches inside Run; the initial
	// snapshot also happens there. Poll briefly until a watch is live.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.mu.Lock()
		live := w.fsw != nil
		w.mu.Unlock()
		if live {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	})
	return ctx
}

func Test_Watcher_ignores_hidden_files(t *testing.T) {
	// Given — IgnoreHidden ativo
	dir := t.TempDir()
	w, err := New(dir, Options{Debounce: 50 * time.Millisecond, PollInterval: time.Hour, IgnoreHidden: true})
	if err != nil {
		t.Fatal(err)
	}
	startWatcher(t, w)

	// When — escreve um arquivo oculto e um normal
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("SECRET=x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Then — só o arquivo normal deve emitir evento
	deadline := time.After(3 * time.Second)
	sawGo := false
	for !sawGo {
		select {
		case ch := <-w.Changes():
			if ch.Path == "main.go" {
				sawGo = true
			} else {
				t.Fatalf("evento inesperado para arquivo oculto: %+v", ch)
			}
		case <-deadline:
			t.Fatal("nenhum evento para main.go")
		}
	}
}

func Test_Watcher_ignores_files_inside_hidden_dirs(t *testing.T) {
	// Given
	dir := t.TempDir()
	w, err := New(dir, Options{Debounce: 50 * time.Millisecond, PollInterval: time.Hour, IgnoreHidden: true})
	if err != nil {
		t.Fatal(err)
	}
	startWatcher(t, w)

	// When — cria pasta oculta e escreve dentro
	hidden := filepath.Join(dir, ".config")
	if err := os.MkdirAll(hidden, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hidden, "app.go"), []byte("package main"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Then — nenhum evento
	select {
	case extra := <-w.Changes():
		t.Fatalf("evento inesperado dentro de pasta oculta: %+v", extra)
	case <-time.After(300 * time.Millisecond):
	}
}

func Test_Watcher_extension_filter_drops_hidden_and_non_code(t *testing.T) {
	// Given — só .go observado + IgnoreHidden
	dir := t.TempDir()
	w, err := New(dir, Options{
		Debounce:     50 * time.Millisecond,
		PollInterval: time.Hour,
		Extensions:   []string{".go"},
		IgnoreHidden: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	startWatcher(t, w)

	// When — escreve .txt (não-código) e .go (código)
	if err := os.WriteFile(filepath.Join(dir, "notas.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte("package main"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Then — só app.go emite
	deadline := time.After(3 * time.Second)
	for {
		select {
		case ch := <-w.Changes():
			if ch.Path != "app.go" {
				t.Fatalf("evento inesperado: %+v", ch)
			}
			return
		case <-deadline:
			t.Fatal("nenhum evento para app.go")
		}
	}
}
