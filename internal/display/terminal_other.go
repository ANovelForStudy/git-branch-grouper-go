//go:build !windows

package display

import "os"

func enableANSI(*os.File) (bool, func()) { return true, func() {} }
