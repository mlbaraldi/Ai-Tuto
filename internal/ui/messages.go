package ui

import "tuto/internal/types"

// tipMsg delivers a finished tip from the LLM worker to the UI.
type tipMsg struct {
	tip types.Tip
}

// analysisErrMsg delivers an analysis failure to the UI.
type analysisErrMsg struct {
	path string
	err  error
}

// WatcherErrMsg is sent to the program when the background watcher fails.
type WatcherErrMsg struct {
	Err error
}

// changeMsg forwards a debounced watcher change into the UI.
type changeMsg struct {
	change types.Change
}

// requestManualMsg is a self-message that starts a manual tip request.
type requestManualMsg struct{}

// clearMsg resets the tip list.
type clearMsg struct{}

// resubscribeMsg tells Update to re-arm the watcher subscription.
type resubscribeMsg struct{}

// tutoFileErrMsg reports a failure maintaining tuto.md.
type tutoFileErrMsg struct {
	err error
}
