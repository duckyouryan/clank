//go:build !windows && !linux && !darwin && !freebsd && !netbsd && !openbsd

package main

import (
	"fmt"
	"os"
	"time"
)

func openShellTTY() (shellTTY, error) {
	return shellTTY{}, fmt.Errorf(M.ShellRawFail, "unsupported")
}

func enterRaw(shellTTY) (func(), error) {
	return nil, fmt.Errorf(M.ShellRawFail, "unsupported")
}

func termCols(shellTTY) int { return 80 }

func readTTY(f *os.File, dst []byte, _ time.Duration) (int, error) {
	return f.Read(dst)
}
