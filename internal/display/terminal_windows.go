package display

import (
	"os"

	"golang.org/x/sys/windows"
)

func enableANSI(file *os.File) (bool, func()) {
	noop := func() {}
	handle := windows.Handle(file.Fd())
	var original uint32
	if windows.GetConsoleMode(handle, &original) != nil {
		// MSYS terminals and redirected streams accept raw ANSI.
		return true, noop
	}
	mode := original | windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	if original == mode {
		return true, noop
	}
	if err := windows.SetConsoleMode(handle, mode); err != nil {
		return false, noop
	}
	return true, func() { _ = windows.SetConsoleMode(handle, original) }
}
