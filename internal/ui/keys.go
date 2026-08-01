package ui

import tea "charm.land/bubbletea/v2"

// Key binding identifiers. Actual bindings are handled in Update via a switch
// on the key's text/code; these constants keep the names in one place.
const (
	keyQuit     = "q"
	keyRequest  = "r"
	keyPause    = "p"
	keyHelp     = "?"
	keyClear    = "c"
	keyOpenDiff = "d"
)

// isQuit reports whether the key press maps to quitting the TUI.
func isQuit(msg tea.KeyPressMsg) bool {
	key := msg.Key()
	ctrlC := key.Mod&tea.ModCtrl != 0 && key.Code == 'c'
	return msg.String() == keyQuit || ctrlC
}

// isRequest reports whether the user asked for a manual tip on the most
// recently changed file.
func isRequest(msg tea.KeyPressMsg) bool {
	return msg.String() == keyRequest
}

// isPause toggles automatic observation.
func isPause(msg tea.KeyPressMsg) bool {
	return msg.String() == keyPause
}

// isHelp toggles the help overlay.
func isHelp(msg tea.KeyPressMsg) bool {
	return msg.String() == keyHelp
}

// isClear removes all tips from the list.
func isClear(msg tea.KeyPressMsg) bool {
	return msg.String() == keyClear
}

// isOpenDiff expands the selected tip's detail.
func isOpenDiff(msg tea.KeyPressMsg) bool {
	return msg.String() == keyOpenDiff
}

// isUp reports cursor-up navigation.
func isUp(msg tea.KeyPressMsg) bool {
	return msg.String() == "k" || msg.Key().Code == tea.KeyUp
}

// isDown reports cursor-down navigation.
func isDown(msg tea.KeyPressMsg) bool {
	return msg.String() == "j" || msg.Key().Code == tea.KeyDown
}
