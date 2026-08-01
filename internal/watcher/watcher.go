// Package watcher observes a repository for file changes using fsnotify for
// instant save detection plus a periodic poll as a fallback (some editors and
// git operations bypass inotify events). Emitted changes are debounced.
package watcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"tuto/internal/types"

	"github.com/fsnotify/fsnotify"
)

// Options configures the watcher behaviour.
type Options struct {
	PollInterval time.Duration
	Debounce     time.Duration
	// ExcludeDirs are directory names (any depth) that are never watched,
	// e.g. ".git", "node_modules".
	ExcludeDirs []string
	// ExcludeFiles are file base names that are never reported, e.g. "tuto.md".
	ExcludeFiles []string
	// Extensions, when non-empty, restricts emitted changes to files with one
	// of these extensions (lowercase, with dot). Empty means all files.
	Extensions []string
	// IgnoreHidden, when true, skips any file or directory whose name starts
	// with a dot (".git", ".env", "foo/.config", ...).
	IgnoreHidden bool
	// IgnoreUnknownLang, when true, drops files whose language cannot be
	// detected (unless Extensions is empty).
	IgnoreUnknownLang bool
}

// Watcher watches a repo root and emits debounced changes on a channel.
type Watcher struct {
	root    string
	opts    Options
	changes chan types.Change

	mu          sync.Mutex
	fsw         *fsnotify.Watcher
	timers      map[string]*time.Timer
	lastMod     map[string]time.Time
	closed      bool
	debounceDur time.Duration
}

// New creates a watcher for root. It does not start observing until Run.
func New(root string, opts Options) (*Watcher, error) {
	if opts.PollInterval <= 0 {
		opts.PollInterval = 30 * time.Second
	}
	if opts.Debounce <= 0 {
		opts.Debounce = 5 * time.Second
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("watcher: absolutize root: %w", err)
	}
	return &Watcher{
		root:        abs,
		opts:        opts,
		changes:     make(chan types.Change, 64),
		timers:      make(map[string]*time.Timer),
		lastMod:     make(map[string]time.Time),
		debounceDur: opts.Debounce,
	}, nil
}

// Changes returns the channel on which debounced changes are delivered.
func (w *Watcher) Changes() <-chan types.Change { return w.changes }

// Run blocks until ctx is cancelled. It registers fsnotify watches, runs the
// periodic poll, and debounces events. Always returns ctx.Err() on shutdown.
func (w *Watcher) Run(ctx context.Context) error {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("watcher: fsnotify: %w", err)
	}
	defer func() { _ = fsw.Close() }()

	w.mu.Lock()
	w.fsw = fsw
	w.mu.Unlock()

	if err := w.addTree(fsw, w.root); err != nil {
		return fmt.Errorf("watcher: register watches: %w", err)
	}

	pollTicker := time.NewTicker(w.opts.PollInterval)
	defer pollTicker.Stop()

	// Initial snapshot so the first poll only reports real changes.
	w.mu.Lock()
	w.snapshotLocked(w.root)
	w.mu.Unlock()

	for {
		select {
		case <-ctx.Done():
			w.shutdown()
			return ctx.Err()
		case ev, ok := <-fsw.Events:
			if !ok {
				return errors.New("watcher: fsnotify event channel closed")
			}
			w.handleFSEvent(ev)
		case err, ok := <-fsw.Errors:
			if !ok {
				return errors.New("watcher: fsnotify error channel closed")
			}
			return fmt.Errorf("watcher: fsnotify: %w", err)
		case <-pollTicker.C:
			w.poll()
		}
	}
}

func (w *Watcher) shutdown() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return
	}
	w.closed = true
	for _, t := range w.timers {
		t.Stop()
	}
	close(w.changes)
}

// addTree registers a recursive fsnotify watch, skipping excluded and hidden
// dirs.
func (w *Watcher) addTree(fsw *fsnotify.Watcher, dir string) error {
	return filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // ignore unreadable entries during walk
		}
		if !d.IsDir() {
			return nil
		}
		base := d.Name()
		if w.opts.IgnoreHidden && strings.HasPrefix(base, ".") {
			return filepath.SkipDir
		}
		for _, ex := range w.opts.ExcludeDirs {
			if base == ex {
				return filepath.SkipDir
			}
		}
		return fsw.Add(path)
	})
}

func (w *Watcher) handleFSEvent(ev fsnotify.Event) {
	if ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
		return
	}
	rel, ok := w.relPath(ev.Name)
	if !ok || w.excluded(rel) {
		return
	}
	if w.opts.IgnoreHidden && strings.HasPrefix(filepath.Base(rel), ".") {
		return
	}
	if ev.Op&fsnotify.Remove != 0 || ev.Op&fsnotify.Rename != 0 {
		w.debounce(rel, types.ChangeRemove)
		return
	}
	if w.opts.Extensions != nil && !w.hasAllowedExt(rel) {
		return
	}
	w.debounce(rel, types.ChangeWrite)
}

func (w *Watcher) poll() {
	w.mu.Lock()
	w.snapshotLocked(w.root)
	w.mu.Unlock()
}

// snapshotLocked walks the tree, compares mtimes against the previous
// snapshot and debounces any file that changed since last poll. Caller holds
// w.mu.
func (w *Watcher) snapshotLocked(dir string) {
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		base := d.Name()
		if w.opts.IgnoreHidden && strings.HasPrefix(base, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			for _, ex := range w.opts.ExcludeDirs {
				if base == ex {
					return filepath.SkipDir
				}
			}
			return nil
		}
		rel, ok := w.relPath(path)
		if !ok || w.excluded(rel) {
			return nil
		}
		if w.opts.Extensions != nil && !w.hasAllowedExt(rel) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		prev, seen := w.lastMod[rel]
		if !seen {
			w.lastMod[rel] = info.ModTime()
			return nil
		}
		if info.ModTime().After(prev) {
			w.lastMod[rel] = info.ModTime()
			w.debounceLocked(rel, types.ChangeWrite)
		}
		return nil
	})
}

// debounce (re)starts the debounce timer for a path and returns immediately.
// The change is emitted only after Debounce elapses without further events.
func (w *Watcher) debounce(rel string, kind types.ChangeKind) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.debounceLocked(rel, kind)
}

func (w *Watcher) debounceLocked(rel string, kind types.ChangeKind) {
	if w.closed {
		return
	}
	if t, ok := w.timers[rel]; ok {
		t.Stop()
	}
	path := rel
	debouncedKind := kind
	w.timers[path] = time.AfterFunc(w.debounceDur, func() {
		w.mu.Lock()
		if w.closed {
			w.mu.Unlock()
			return
		}
		w.mu.Unlock()
		select {
		case w.changes <- types.Change{Path: path, Kind: debouncedKind}:
		default:
			// Channel full; drop the event rather than block the timer.
		}
	})
}

// relPath returns the slash-separated path relative to the repo root.
func (w *Watcher) relPath(abs string) (string, bool) {
	rel, err := filepath.Rel(w.root, abs)
	if err != nil {
		return "", false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

func (w *Watcher) excluded(rel string) bool {
	// Never report the watcher's own lock files or git internals.
	for _, seg := range strings.Split(rel, "/") {
		for _, ex := range w.opts.ExcludeDirs {
			if seg == ex {
				return true
			}
		}
	}
	base := filepath.Base(rel)
	for _, ex := range w.opts.ExcludeFiles {
		if base == ex {
			return true
		}
	}
	return false
}

func (w *Watcher) hasAllowedExt(rel string) bool {
	ext := strings.ToLower(filepath.Ext(rel))
	for _, want := range w.opts.Extensions {
		if ext == want {
			return true
		}
	}
	return false
}
