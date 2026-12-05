//go:build !windows

package display

// PrepareTerminal leaves the terminal mode unchanged on non-Windows systems.
func PrepareTerminal() func() { return func() {} }
