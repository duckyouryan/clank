//go:build linux || darwin || freebsd || netbsd || openbsd

package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

func openShellTTY() (shellTTY, error) {
	f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return shellTTY{}, err
	}
	return shellTTY{in: f, out: f}, nil
}

func enterRaw(t shellTTY) (func(), error) {
	fd := int(t.in.Fd())
	var old syscall.Termios
	if err := ioctlPtr(fd, ioctlReadTermios, unsafe.Pointer(&old)); err != nil {
		return nil, fmt.Errorf(M.ShellRawFail, err)
	}
	raw := old
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if err := ioctlPtr(fd, ioctlWriteTermios, unsafe.Pointer(&raw)); err != nil {
		return nil, fmt.Errorf(M.ShellRawFail, err)
	}
	fmt.Fprint(t.out, "\x1b[?2004h")
	return func() {
		fmt.Fprint(t.out, "\x1b[?2004l")
		_ = ioctlPtr(fd, ioctlWriteTermios, unsafe.Pointer(&old))
	}, nil
}

func termCols(t shellTTY) int {
	f := t.out
	if f == nil {
		f = t.in
	}
	if f == nil {
		return 80
	}
	var ws winSize
	if ioctlPtr(int(f.Fd()), ioctlWinSize, unsafe.Pointer(&ws)) != nil || ws.Col < 8 {
		return 80
	}
	return int(ws.Col)
}

func readTTY(f *os.File, dst []byte, wait time.Duration) (int, error) {
	if wait > 0 {
		if err := f.SetReadDeadline(time.Now().Add(wait)); err != nil {
			return 0, err
		}
		defer f.SetReadDeadline(time.Time{})
	}
	n, err := f.Read(dst)
	if err != nil && isTimeout(err) {
		return n, nil
	}
	return n, err
}

func isTimeout(err error) bool {
	ne, ok := err.(interface{ Timeout() bool })
	return ok && ne.Timeout()
}

func ioctlPtr(fd int, req uint, p unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(req), uintptr(p))
	if errno != 0 {
		return errno
	}
	return nil
}

type winSize struct {
	Row, Col, Xpixel, Ypixel uint16
}
