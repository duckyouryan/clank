//go:build windows

package main

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func startClank(exe string, args []string) (*exec.Cmd, error) {
	cmd := exec.Command(exe)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// argv на Windows — одна строка. Без кавычек перевод строки в вопросе
	// разрезает её, и ask видит обрубок.
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: winCmdLine(exe, args)}
	return cmd, cmd.Start()
}

func winCmdLine(exe string, args []string) string {
	all := make([]string, 0, len(args)+1)
	all = append(all, exe)
	all = append(all, args...)
	var b strings.Builder
	for i, a := range all {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(quoteWin(a))
	}
	return b.String()
}

func quoteWin(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	slashes := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			slashes++
		case '"':
			for slashes > 0 {
				b.WriteString(`\\`)
				slashes--
			}
			b.WriteString(`\"`)
		default:
			for slashes > 0 {
				b.WriteByte('\\')
				slashes--
			}
			b.WriteByte(s[i])
		}
	}
	for slashes > 0 {
		b.WriteString(`\\`)
		slashes--
	}
	b.WriteByte('"')
	return b.String()
}
