package display

import (
	"os"

	"github.com/fatih/color"
	"golang.org/x/sys/windows"
)

// PrepareTerminal writes directly to stdout and enables native ANSI processing
// when needed. The returned function restores the original console mode.
func PrepareTerminal() func() {
	color.Output = os.Stdout
	if !color.NoColor {
		handle := windows.Handle(os.Stdout.Fd())
		var mode uint32
		if windows.GetConsoleMode(handle, &mode) == nil && mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING == 0 {
			if windows.SetConsoleMode(handle, mode|windows.ENABLE_PROCESSED_OUTPUT|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) == nil {
				return func() { _ = windows.SetConsoleMode(handle, mode) }
			}
			color.NoColor = true
		}
	}
	return func() {}
}
