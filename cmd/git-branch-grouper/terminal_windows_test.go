package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestConPTYChild(t *testing.T) {
	if separator := slices.Index(os.Args, "--"); separator >= 0 {
		out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		status := run(os.Args[separator+1:], out, out)
		out.Close()
		os.Exit(status)
	}
}

func TestColoredOutputInWindowsPseudoConsole(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "")
	repo := branchFixture(t, 1000)

	inputRead, inputWrite, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer inputRead.Close()
	defer inputWrite.Close()
	outputRead, outputWrite, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer outputRead.Close()
	defer outputWrite.Close()
	var terminal windows.Handle
	if err := windows.CreatePseudoConsole(windows.Coord{X: 120, Y: 40}, windows.Handle(inputRead.Fd()), windows.Handle(outputWrite.Fd()), 0, &terminal); err != nil {
		t.Fatal(err)
	}
	inputRead.Close()
	outputWrite.Close()

	output := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(outputRead)
		output <- string(data)
	}()
	defer func() {
		if terminal != 0 {
			go windows.ClosePseudoConsole(terminal)
		}
	}()

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	args := append([]string{exe, "-test.run=^TestConPTYChild$", "--"}, stressArgs(repo)...)
	cmdline, err := windows.UTF16FromString(windows.ComposeCommandLine(args))
	if err != nil {
		t.Fatal(err)
	}
	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		t.Fatal(err)
	}
	defer attrs.Delete()
	// The ConPTY attribute takes the handle itself in lpValue.
	update := windows.NewLazySystemDLL("kernel32.dll").NewProc("UpdateProcThreadAttribute")
	ok, _, callErr := update.Call(uintptr(unsafe.Pointer(attrs.List())), 0, windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, uintptr(terminal), unsafe.Sizeof(terminal), 0, 0)
	if ok == 0 {
		t.Fatal(callErr)
	}
	startup := windows.StartupInfoEx{ProcThreadAttributeList: attrs.List()}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	var process windows.ProcessInformation
	if err := windows.CreateProcess(nil, &cmdline[0], nil, nil, false, windows.EXTENDED_STARTUPINFO_PRESENT, nil, nil, &startup.StartupInfo, &process); err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(process.Process)
	defer windows.CloseHandle(process.Thread)
	state, err := windows.WaitForSingleObject(process.Process, 15_000)
	if err != nil || state != windows.WAIT_OBJECT_0 {
		_ = windows.TerminateProcess(process.Process, 1)
		t.Fatalf("CLI failed to exit in ConPTY within 15s: state %#x, error %v", state, err)
	}

	var code uint32
	if err := windows.GetExitCodeProcess(process.Process, &code); err != nil {
		t.Fatal(err)
	}
	go windows.ClosePseudoConsole(terminal)
	terminal = 0

	select {
	case text := <-output:
		if code != 0 {
			t.Fatalf("CLI exited %d: %s", code, text)
		}
		// ConPTY emits incremental screen updates, so TestLargeBranchList
		// checks the exact rows on a stream without terminal redraws.
		if !strings.Contains(text, "backup/") || !regexp.MustCompile("branch-[0-9]{4}").MatchString(text) {
			t.Fatal("expected a branch group and branch rows in the console output")
		}
		color := regexp.MustCompile("\x1b\\[[0-9;]*[1-9][0-9;]*m")
		if !color.MatchString(text) {
			t.Fatalf("expected ANSI colors in ConPTY, got %q", text[:min(400, len(text))])
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out draining ConPTY output")
	}
}
