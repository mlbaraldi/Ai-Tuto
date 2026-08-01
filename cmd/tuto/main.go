// Command tuto is a TUI coding tutor that watches a repository and gives
// implementation tips from an LLM. Run it inside a tmux pane.
package main

import (
	"fmt"
	"os"

	"tuto/internal/cmd"
)

func main() {
	if err := cmd.NewRoot().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "tuto:", err)
		os.Exit(1)
	}
}
