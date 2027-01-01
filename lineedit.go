package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Редактор строки для шела. Сырой режим нужен, потому что строчный
// редактор терминала не отличает Shift+Enter от Enter и не отдаёт Alt.
// Shift+Enter терминалы шлют по-разному, поэтому новая строка ещё и по Ctrl+J.

type shellTTY struct {
	in  *os.File
	out *os.File
}

func (t shellTTY) close() {
	if t.in != nil {
		_ = t.in.Close()
	}
	if t.out != nil && t.out != t.in {
		_ = t.out.Close()
	}
}

type keyCode int

const (
	keyIgnore keyCode = iota
	keyChar
	keyEnter
	keyNL
	keyBS
	keyDel
	keyLeft
	keyRight
	keyHome
	keyEnd
	keyWordLeft
	keyWordRight
	keyWordBack
	keyWordDel
	keyCtrlC
	keyCtrlD
	keyPasteStart
	keyPaste
)

type key struct {
	code  keyCode
	r     rune
	paste string
}

func readPrompt(t shellTTY) (string, bool, error) {
	restore, err := enterRaw(t)
	if err != nil {
		return "", false, err
	}
	defer restore()

	ed := &editor{out: t.out}
	ed.redraw()
	rd := &keyReader{f: t.in}
	for {
		k, err := rd.key()
		if err != nil {
			if err == io.EOF {
				ed.finish()
				return "", true, nil
			}
			return "", false, err
		}
		if k.code == keyPasteStart {
			s, err := rd.readPaste()
			if err != nil {
				return "", false, err
			}
			k = key{code: keyPaste, paste: s}
		}
		done, quit := ed.apply(k)
		if done {
			ed.finish()
			return string(ed.buf), quit, nil
		}
		ed.redraw()
	}
}

type editor struct {
	out    *os.File
	buf    []rune
	pos    int
	curRow int
}

func (e *editor) apply(k key) (done, quit bool) {
	switch k.code {
	case keyChar:
		e.buf, e.pos = insertRunes(e.buf, e.pos, []rune{k.r})
	case keyNL, keyPaste:
		text := k.paste
		if k.code == keyNL {
			text = "\n"
		}
		e.buf, e.pos = insertRunes(e.buf, e.pos, []rune(text))
	case keyEnter:
		if strings.TrimSpace(string(e.buf)) == "" {
			return false, false
		}
		return true, false
	case keyBS:
		if e.pos > 0 {
			e.buf = append(e.buf[:e.pos-1], e.buf[e.pos:]...)
			e.pos--
		}
	case keyDel:
		if e.pos < len(e.buf) {
			e.buf = append(e.buf[:e.pos], e.buf[e.pos+1:]...)
		}
	case keyLeft:
		if e.pos > 0 {
			e.pos--
		}
	case keyRight:
		if e.pos < len(e.buf) {
			e.pos++
		}
	case keyHome:
		e.pos = 0
	case keyEnd:
		e.pos = len(e.buf)
	case keyWordLeft:
		e.pos = wordLeft(e.buf, e.pos)
	case keyWordRight:
		e.pos = wordRight(e.buf, e.pos)
	case keyWordBack:
		e.buf, e.pos = deleteSpan(e.buf, wordLeft(e.buf, e.pos), e.pos)
	case keyWordDel:
		e.buf, e.pos = deleteSpan(e.buf, e.pos, wordRight(e.buf, e.pos))
	case keyCtrlC:
		e.buf = nil
		e.pos = 0
	case keyCtrlD:
		if len(e.buf) == 0 {
			return true, true
		}
		if e.pos < len(e.buf) {
			e.buf = append(e.buf[:e.pos], e.buf[e.pos+1:]...)
		}
	}
	return false, false
}

func (e *editor) redraw() {
	width := termCols(shellTTY{out: e.out}) - 1
	out, row, _ := layoutInput(e.buf, e.pos, width)
	if e.curRow > 0 {
		fmt.Fprintf(e.out, "\x1b[%dA", e.curRow)
	}
	fmt.Fprint(e.out, "\r\x1b[J")
	fmt.Fprint(e.out, out)
	_, endRow, _ := layoutInput(e.buf, len(e.buf), width)
	if endRow > 0 {
		fmt.Fprintf(e.out, "\x1b[%dA", endRow)
	}
	fmt.Fprint(e.out, "\r")
	if row > 0 {
		fmt.Fprintf(e.out, "\x1b[%dB", row)
	}
	if col := cursorCol(e.buf, e.pos, width); col > 0 {
		fmt.Fprintf(e.out, "\x1b[%dC", col)
	}
	e.curRow = row
}

func (e *editor) finish() {
	e.pos = len(e.buf)
	e.redraw()
	fmt.Fprint(e.out, "\r\n")
	e.curRow = 0
}

func cursorCol(text []rune, pos, width int) int {
	_, _, col := layoutInput(text, pos, width)
	return col
}

// layoutInput рисует приглашение и текст, сам перенося строку за колонку
// до края: автоперенос терминала и наш учёт курсора расходятся на последней
// колонке. Курсор — место, куда встанет следующий символ.
func layoutInput(text []rune, pos, width int) (out string, row, col int) {
	if width < 8 {
		width = 8
	}
	if pos > len(text) {
		pos = len(text)
	}
	if pos < 0 {
		pos = 0
	}
	var b strings.Builder
	row, col = 0, 0
	place := func(r rune) {
		if r == '\n' {
			b.WriteByte('\n')
			row++
			col = 0
			return
		}
		w := runeWidth(r)
		if col+w > width {
			b.WriteByte('\n')
			row++
			col = 0
		}
		b.WriteRune(r)
		col += w
	}
	place('>')
	place(' ')
	curRow, curCol := row, col
	for i, r := range text {
		if i == pos {
			curRow, curCol = row, col
		}
		place(r)
	}
	if pos == len(text) {
		curRow, curCol = row, col
	}
	return b.String(), curRow, curCol
}

func runeWidth(r rune) int {
	if r < 0x20 || r == 0x7f {
		return 0
	}
	if (r >= 0x1100 && r <= 0x115F) ||
		(r >= 0x2E80 && r <= 0xA4CF) ||
		(r >= 0xAC00 && r <= 0xD7A3) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0xFE10 && r <= 0xFE6F) ||
		(r >= 0xFF00 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6) {
		return 2
	}
	return 1
}

func insertRunes(buf []rune, pos int, add []rune) ([]rune, int) {
	if pos > len(buf) {
		pos = len(buf)
	}
	if pos < 0 {
		pos = 0
	}
	out := make([]rune, 0, len(buf)+len(add))
	out = append(out, buf[:pos]...)
	out = append(out, add...)
	out = append(out, buf[pos:]...)
	return out, pos + len(add)
}

func deleteSpan(buf []rune, from, to int) ([]rune, int) {
	if from < 0 {
		from = 0
	}
	if to > len(buf) {
		to = len(buf)
	}
	if to <= from {
		return buf, from
	}
	out := make([]rune, 0, len(buf)-(to-from))
	out = append(out, buf[:from]...)
	out = append(out, buf[to:]...)
	return out, from
}

func wordLeft(s []rune, pos int) int {
	if pos > len(s) {
		pos = len(s)
	}
	for pos > 0 && unicode.IsSpace(s[pos-1]) {
		pos--
	}
	for pos > 0 && !unicode.IsSpace(s[pos-1]) {
		pos--
	}
	return pos
}

func wordRight(s []rune, pos int) int {
	if pos < 0 {
		pos = 0
	}
	for pos < len(s) && !unicode.IsSpace(s[pos]) {
		pos++
	}
	for pos < len(s) && unicode.IsSpace(s[pos]) {
		pos++
	}
	return pos
}

type keyReader struct {
	f       *os.File
	pending []byte
}

func (r *keyReader) key() (key, error) {
	if len(r.pending) == 0 {
		n, err := r.fill(0)
		if n == 0 {
			if err == nil {
				err = io.EOF
			}
			return key{}, err
		}
	}
	b := r.pending[0]
	if b == 0x1b {
		return r.popEsc()
	}
	if b == '\r' {
		r.pending = r.pending[1:]
		r.eatLF()
		return key{code: keyEnter}, nil
	}
	if b < 0x80 {
		r.pending = r.pending[1:]
		return keyFromASCII(b), nil
	}
	n := utf8Len(b)
	for len(r.pending) < n {
		got, err := r.fill(40 * time.Millisecond)
		if err != nil {
			return key{}, err
		}
		if got == 0 {
			r.pending = r.pending[1:]
			return key{code: keyIgnore}, nil
		}
	}
	ru, size := utf8.DecodeRune(r.pending[:n])
	if ru == utf8.RuneError {
		r.pending = r.pending[1:]
		return key{code: keyIgnore}, nil
	}
	r.pending = r.pending[size:]
	return key{code: keyChar, r: ru}, nil
}

func (r *keyReader) eatLF() {
	if len(r.pending) == 0 {
		_, _ = r.fill(5 * time.Millisecond)
	}
	if len(r.pending) > 0 && r.pending[0] == '\n' {
		r.pending = r.pending[1:]
	}
}

func (r *keyReader) popEsc() (key, error) {
	for !escComplete(r.pending) {
		n, err := r.fill(40 * time.Millisecond)
		if err != nil {
			return key{}, err
		}
		if n == 0 {
			if len(r.pending) > 0 && r.pending[0] == 0x1b {
				r.pending = r.pending[1:]
			}
			return key{code: keyIgnore}, nil
		}
	}
	n := escLen(r.pending)
	seq := append([]byte(nil), r.pending[:n]...)
	r.pending = r.pending[n:]
	return parseTermSeq(seq), nil
}

func (r *keyReader) readPaste() (string, error) {
	end := []byte("\x1b[201~")
	var data []byte
	for {
		if i := indexBytes(r.pending, end); i >= 0 {
			data = append(data, r.pending[:i]...)
			r.pending = r.pending[i+len(end):]
			break
		}
		if len(r.pending) > len(end) {
			keep := len(end) - 1
			data = append(data, r.pending[:len(r.pending)-keep]...)
			r.pending = r.pending[len(r.pending)-keep:]
		}
		n, err := r.fill(200 * time.Millisecond)
		if err != nil {
			return "", err
		}
		if n == 0 {
			data = append(data, r.pending...)
			r.pending = nil
			break
		}
	}
	s := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n"), nil
}

func (r *keyReader) fill(wait time.Duration) (int, error) {
	var buf [128]byte
	n, err := readTTY(r.f, buf[:], wait)
	if n > 0 {
		r.pending = append(r.pending, buf[:n]...)
	}
	return n, err
}

func indexBytes(b, sub []byte) int {
	if len(sub) == 0 || len(b) < len(sub) {
		return -1
	}
	for i := 0; i+len(sub) <= len(b); i++ {
		match := true
		for j := range sub {
			if b[i+j] != sub[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func utf8Len(b byte) int {
	switch {
	case b&0xE0 == 0xC0:
		return 2
	case b&0xF0 == 0xE0:
		return 3
	case b&0xF8 == 0xF0:
		return 4
	default:
		return 1
	}
}

func keyFromASCII(b byte) key {
	switch b {
	case '\n':
		return key{code: keyNL}
	case 0x7f, 0x08:
		return key{code: keyBS}
	case 0x03:
		return key{code: keyCtrlC}
	case 0x04:
		return key{code: keyCtrlD}
	case 0x17:
		return key{code: keyWordBack}
	default:
		if b >= 0x20 && b < 0x7f {
			return key{code: keyChar, r: rune(b)}
		}
		return key{code: keyIgnore}
	}
}

func escComplete(b []byte) bool {
	if len(b) < 2 || b[0] != 0x1b {
		return false
	}
	switch b[1] {
	case '[':
		return csiEnd(b) > 0
	case 'O':
		return len(b) >= 3
	default:
		return true
	}
}

func escLen(b []byte) int {
	if len(b) < 2 {
		return len(b)
	}
	switch b[1] {
	case '[':
		if n := csiEnd(b); n > 0 {
			return n
		}
	case 'O':
		if len(b) >= 3 {
			return 3
		}
	default:
		return 2
	}
	return len(b)
}

func csiEnd(b []byte) int {
	for i := 2; i < len(b); i++ {
		if b[i] >= 0x40 && b[i] <= 0x7e {
			return i + 1
		}
	}
	return 0
}

func parseTermSeq(seq []byte) key {
	if len(seq) < 2 || seq[0] != 0x1b {
		return key{code: keyIgnore}
	}
	switch seq[1] {
	case 0x7f, 0x08:
		return key{code: keyWordBack}
	case '\r', '\n':
		return key{code: keyNL}
	case 'b', 'B':
		return key{code: keyWordLeft}
	case 'f', 'F':
		return key{code: keyWordRight}
	case 'd', 'D':
		return key{code: keyWordDel}
	case '[':
		return parseCSI(seq[2:])
	case 'O':
		if len(seq) < 3 {
			return key{code: keyIgnore}
		}
		switch seq[2] {
		case 'C':
			return key{code: keyRight}
		case 'D':
			return key{code: keyLeft}
		case 'H':
			return key{code: keyHome}
		case 'F':
			return key{code: keyEnd}
		default:
			return key{code: keyIgnore}
		}
	default:
		return key{code: keyIgnore}
	}
}

func parseCSI(b []byte) key {
	params, final, ok := splitCSI(b)
	if !ok {
		return key{code: keyIgnore}
	}
	mod := 1
	if len(params) >= 2 {
		mod = params[1]
	}
	word := mod == 3 || mod == 5 || mod == 9
	switch final {
	case 'C':
		if word {
			return key{code: keyWordRight}
		}
		return key{code: keyRight}
	case 'D':
		if word {
			return key{code: keyWordLeft}
		}
		return key{code: keyLeft}
	case 'H':
		return key{code: keyHome}
	case 'F':
		return key{code: keyEnd}
	case 'A', 'B':
		return key{code: keyIgnore}
	case '~':
		n := 0
		if len(params) > 0 {
			n = params[0]
		}
		switch n {
		case 1, 7:
			return key{code: keyHome}
		case 4, 8:
			return key{code: keyEnd}
		case 3:
			if word {
				return key{code: keyWordDel}
			}
			return key{code: keyDel}
		case 13:
			if mod == 2 {
				return key{code: keyNL}
			}
		case 27:
			if len(params) >= 3 && params[1] == 2 && params[2] == 13 {
				return key{code: keyNL}
			}
		case 200:
			return key{code: keyPasteStart}
		}
	case 'u':
		if len(params) > 0 && params[0] == 13 && mod == 2 {
			return key{code: keyNL}
		}
	}
	return key{code: keyIgnore}
}

func splitCSI(b []byte) (params []int, final byte, ok bool) {
	i := 0
	cur := 0
	saw := false
	for i < len(b) {
		c := b[i]
		if c >= '0' && c <= '9' {
			cur = cur*10 + int(c-'0')
			saw = true
			i++
			continue
		}
		if c == ';' {
			params = append(params, cur)
			cur = 0
			saw = false
			i++
			continue
		}
		break
	}
	if i >= len(b) {
		return nil, 0, false
	}
	if saw {
		params = append(params, cur)
	}
	return params, b[i], true
}
