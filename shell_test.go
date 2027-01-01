package main

import (
	"os"
	"strings"
	"testing"
)

func TestClassifyShellLine(t *testing.T) {
	cases := []struct {
		in   string
		cmd  bool
		body string
	}{
		{"почему", false, "почему"},
		{"/mode", true, "/mode"},
		{"/mode R", true, "/mode R"},
		{"//mode", false, "/mode"},
		{"//", false, "/"},
		{" /mode", false, " /mode"},
	}
	for _, c := range cases {
		cmd, body := classifyShellLine(c.in)
		if cmd != c.cmd || body != c.body {
			t.Errorf("%q: got cmd=%v body=%q", c.in, cmd, body)
		}
	}
}

func TestShellArgs(t *testing.T) {
	st := shellState{profile: "p", model: "m", mode: ModeR, reason: "off", resume: true}
	got := strings.Join(shellArgs(st, "hi\nthere"), "\x00")
	want := strings.Join([]string{"ask", "-r", "-p", "p", "-m", "m", "-R", "--reasoning", "off", "--", "hi\nthere"}, "\x00")
	if got != want {
		t.Errorf("args:\n got %q\nwant %q", got, want)
	}
	fresh := strings.Join(shellArgs(shellState{}, "hi"), "\x00")
	if fresh != strings.Join([]string{"ask", "--", "hi"}, "\x00") {
		t.Errorf("fresh args: %q", fresh)
	}
	if strings.Join(shellArgs(shellState{mode: Mode0}, "x"), "\x00") != strings.Join([]string{"ask", "-0", "--", "x"}, "\x00") {
		t.Errorf("mode 0 flag")
	}
}

func TestShellDispatchDoesNotSave(t *testing.T) {
	applyLang(LangEN)
	path := writeConfig(t, `{
	  "active": "home",
	  "mode": "W",
	  "profiles": {
	    "home": {
	      "base_url": "http://x",
	      "reasoning_default": "low",
	      "models": [
	        {"id": "big", "tools": true, "reasoning": "high"},
	        {"id": "small", "tools": true, "disabled": true, "reasoning": "off"},
	        {"id": "plain", "tools": true}
	      ]
	    },
	    "other": {"base_url": "http://y", "models": [{"id": "tiny", "tools": false}]}
	  }
	}`)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var st shellState
	header, err := shellView(st)
	if err != nil {
		t.Fatal(err)
	}
	if header != "home/big, reasoning on, W" {
		t.Errorf("header %q", header)
	}
	if _, _, err := shellDispatch(&st, "/mode"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := shellDispatch(&st, "/mode X"); err != nil {
		t.Fatal(err)
	}
	if st.mode != ModeX {
		t.Errorf("mode %q", st.mode)
	}
	if _, _, err := shellDispatch(&st, "/reasoning off"); err != nil {
		t.Fatal(err)
	}
	header, _ = shellView(st)
	if header != "home/big, reasoning off, X" {
		t.Errorf("after off %q", header)
	}
	if _, _, err := shellDispatch(&st, "/reasoning on"); err != nil {
		t.Fatal(err)
	}
	if st.reason != "high" {
		t.Errorf("on should take the model level, got %q", st.reason)
	}
	if _, _, err := shellDispatch(&st, "/model 2"); err != nil {
		t.Fatal(err)
	}
	if st.model != "small" {
		t.Errorf("model %q", st.model)
	}
	if _, _, err := shellDispatch(&st, "/reasoning on"); err == nil {
		t.Error("model off and no profile fallthrough must fail")
	}
	st.model = "plain"
	st.reason = ""
	if _, _, err := shellDispatch(&st, "/reasoning on"); err != nil {
		t.Fatal(err)
	}
	if st.reason != "low" {
		t.Errorf("empty model reasoning should use the profile, got %q", st.reason)
	}
	lines, exit, err := shellDispatch(&st, "/profile")
	if err != nil || exit || !strings.Contains(strings.Join(lines, "\n"), "* home") {
		t.Errorf("profile list: exit=%v err=%v lines=%v", exit, err, lines)
	}
	st.resume = true
	lines, _, err = shellDispatch(&st, "/profile other")
	if err != nil {
		t.Fatal(err)
	}
	if st.profile != "other" || st.model != "" || st.resume || !strings.Contains(lines[0], "cleared") {
		t.Errorf("switch: %+v lines=%v", st, lines)
	}
	if _, exit, err := shellDispatch(&st, "/quit"); err != nil || !exit {
		t.Errorf("quit exit=%v err=%v", exit, err)
	}
	if _, _, err := shellDispatch(&st, "/nope"); err == nil {
		t.Error("unknown command must fail")
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(before) {
		t.Error("shell commands wrote the config")
	}
}

func TestWordMotion(t *testing.T) {
	s := []rune("hello world")
	if wordLeft(s, len(s)) != 6 || wordLeft(s, 6) != 0 {
		t.Errorf("wordLeft %d %d", wordLeft(s, len(s)), wordLeft(s, 6))
	}
	if wordRight(s, 0) != 6 || wordRight(s, 6) != 11 {
		t.Errorf("wordRight %d %d", wordRight(s, 0), wordRight(s, 6))
	}
	buf, pos := deleteSpan(s, wordLeft(s, len(s)), len(s))
	if string(buf) != "hello " || pos != 6 {
		t.Errorf("delete word back %q %d", string(buf), pos)
	}
}

func TestLayoutInput(t *testing.T) {
	_, row, col := layoutInput([]rune("ab"), 1, 10)
	if row != 0 || col != 3 {
		t.Errorf("cursor before b: row=%d col=%d", row, col)
	}
	_, row, col = layoutInput([]rune("abcdefg"), 7, 8)
	if row != 1 || col != 1 {
		t.Errorf("wrap: row=%d col=%d", row, col)
	}
}

func TestParseTermSeq(t *testing.T) {
	cases := []struct {
		seq  string
		code keyCode
	}{
		{"\x1b[C", keyRight},
		{"\x1b[D", keyLeft},
		{"\x1b[1;3C", keyWordRight},
		{"\x1b[1;3D", keyWordLeft},
		{"\x1b[1;5D", keyWordLeft},
		{"\x1b[3~", keyDel},
		{"\x1b[3;3~", keyWordDel},
		{"\x1bb", keyWordLeft},
		{"\x1bf", keyWordRight},
		{"\x1b\x7f", keyWordBack},
		{"\x1b[13;2u", keyNL},
		{"\x1b[27;2;13~", keyNL},
		{"\x1b[200~", keyPasteStart},
		{"\x1bOA", keyIgnore},
		{"\x1bOH", keyHome},
	}
	for _, c := range cases {
		if got := parseTermSeq([]byte(c.seq)); got.code != c.code {
			t.Errorf("%q: got %d want %d", c.seq, got.code, c.code)
		}
	}
}

func TestEditorKeys(t *testing.T) {
	ed := &editor{buf: []rune("ab cd"), pos: 5}
	ed.apply(key{code: keyWordBack})
	if string(ed.buf) != "ab " || ed.pos != 3 {
		t.Errorf("alt-backspace %q %d", string(ed.buf), ed.pos)
	}
	ed.apply(key{code: keyCtrlC})
	if len(ed.buf) != 0 || ed.pos != 0 {
		t.Errorf("ctrl-c did not clear")
	}
	ed.apply(key{code: keyChar, r: 'x'})
	ed.apply(key{code: keyNL})
	ed.apply(key{code: keyChar, r: 'y'})
	if string(ed.buf) != "x\ny" {
		t.Errorf("newline %q", string(ed.buf))
	}
	done, quit := ed.apply(key{code: keyEnter})
	if !done || quit {
		t.Errorf("enter done=%v quit=%v", done, quit)
	}
	ed.buf = nil
	done, quit = ed.apply(key{code: keyCtrlD})
	if !done || !quit {
		t.Errorf("ctrl-d on empty done=%v quit=%v", done, quit)
	}
}
