//go:build windows

package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32                       = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode             = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode             = kernel32.NewProc("SetConsoleMode")
	procGetConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
	procWaitForSingleObject        = kernel32.NewProc("WaitForSingleObject")
)

const (
	enableProcessedInput        = 0x0001
	enableLineInput             = 0x0002
	enableEchoInput             = 0x0004
	enableVirtualTerminalInput  = 0x0200
	enableVirtualTerminalOutput = 0x0004
)

func openShellTTY() (shellTTY, error) {
	in, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if err != nil {
		return shellTTY{}, err
	}
	out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		in.Close()
		return shellTTY{}, err
	}
	return shellTTY{in: in, out: out}, nil
}

func enterRaw(t shellTTY) (func(), error) {
	inH := syscall.Handle(t.in.Fd())
	outH := syscall.Handle(t.out.Fd())
	inMode, err := consoleMode(inH)
	if err != nil {
		return nil, fmt.Errorf(M.ShellRawFail, err)
	}
	outMode, err := consoleMode(outH)
	if err != nil {
		return nil, fmt.Errorf(M.ShellRawFail, err)
	}
	rawIn := (inMode &^ (enableProcessedInput | enableLineInput | enableEchoInput)) | enableVirtualTerminalInput
	if err := setConsoleMode(inH, rawIn); err != nil {
		return nil, fmt.Errorf(M.ShellRawFail, err)
	}
	_ = setConsoleMode(outH, outMode|enableVirtualTerminalOutput)
	fmt.Fprint(t.out, "\x1b[?2004h")
	return func() {
		fmt.Fprint(t.out, "\x1b[?2004l")
		_ = setConsoleMode(inH, inMode)
		_ = setConsoleMode(outH, outMode)
	}, nil
}

func consoleMode(h syscall.Handle) (uint32, error) {
	var mode uint32
	r, _, err := procGetConsoleMode.Call(uintptr(h), uintptr(unsafe.Pointer(&mode)))
	if r == 0 {
		return 0, err
	}
	return mode, nil
}

func setConsoleMode(h syscall.Handle, mode uint32) error {
	r, _, err := procSetConsoleMode.Call(uintptr(h), uintptr(mode))
	if r == 0 {
		return err
	}
	return nil
}

type coord struct{ x, y int16 }
type smallRect struct{ left, top, right, bottom int16 }
type consoleScreenBufferInfo struct {
	size    coord
	cursor  coord
	attrs   uint16
	window  smallRect
	maximum coord
}

func termCols(t shellTTY) int {
	var info consoleScreenBufferInfo
	r, _, _ := procGetConsoleScreenBufferInfo.Call(uintptr(t.out.Fd()), uintptr(unsafe.Pointer(&info)))
	if r == 0 {
		return 80
	}
	w := int(info.window.right - info.window.left + 1)
	if w < 8 {
		return 80
	}
	return w
}

func readTTY(f *os.File, dst []byte, wait time.Duration) (int, error) {
	if wait > 0 {
		ms := wait.Milliseconds()
		if ms < 1 {
			ms = 1
		}
		r, _, _ := procWaitForSingleObject.Call(uintptr(f.Fd()), uintptr(ms))
		if r != 0 {
			return 0, nil
		}
	}
	return f.Read(dst)
}
