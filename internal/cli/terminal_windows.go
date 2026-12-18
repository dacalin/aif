package cli

import (
	"os"

	"golang.org/x/sys/windows"
)

// Older Windows consoles without VT support use the plain dashboard.
func enableTerminal() (func(), bool) {
	handle := windows.Handle(os.Stdout.Fd())
	var mode uint32
	if windows.GetConsoleMode(handle, &mode) != nil || windows.SetConsoleMode(handle, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) != nil {
		return nil, false
	}
	return func() { windows.SetConsoleMode(handle, mode) }, true
}
