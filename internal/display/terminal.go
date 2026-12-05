package display

import (
	"io"
	"os"

	"github.com/mattn/go-isatty"
)

// PrepareTerminal selects ANSI colors and returns a function that restores the terminal mode.
func PrepareTerminal(out io.Writer, mode string) (bool, func()) {
	noop := func() {}
	if mode == "never" {
		return false, noop
	}
	file, isFile := out.(*os.File)
	if mode == "auto" && (os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" ||
		!isFile || (!isatty.IsTerminal(file.Fd()) && !isatty.IsCygwinTerminal(file.Fd()))) {
		return false, noop
	}
	if !isFile {
		return true, noop
	}
	return enableANSI(file)
}
