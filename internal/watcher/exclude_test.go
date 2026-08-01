package watcher

import "testing"

func Test_ExcludeFiles_drops_tuto_md(t *testing.T) {
	// Given
	w := &Watcher{opts: Options{ExcludeFiles: []string{"tuto.md"}}}

	// Then
	cases := []struct {
		path string
		want bool
	}{
		{"tuto.md", true},
		{"docs/tuto.md", true},
		{"main.go", false},
		{"tuto.md.bak", false},
	}
	for _, c := range cases {
		if got := w.excluded(c.path); got != c.want {
			t.Errorf("excluded(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}
