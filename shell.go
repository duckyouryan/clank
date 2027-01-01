package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
)

// shellState — правки интерактивной сессии. Пустые поля значат «как в
// конфиге». В файл не пишутся: каждый вопрос уходит обычным `clank ask`
// с флагами на один запуск.
type shellState struct {
	profile string
	model   string
	mode    ToolMode
	reason  string // "" = из конфига, "off" или конкретный уровень
	resume  bool
}

func cmdShell(args []string) int {
	if len(args) > 0 {
		switch args[0] {
		case "-h", "--help", "help":
			fmt.Println(M.HelpShell)
			return exitOK
		default:
			fail(M.UnexpectedArg, args[0])
			fmt.Fprintln(os.Stderr, M.ShellUsage)
			return exitConfig
		}
	}
	// Свой fd, не ttyIO: у того буфер, и посимвольный ввод потерял бы
	// уже прочитанное. Дочерний ask открывает терминал сам.
	tty, err := openShellTTY()
	if err != nil {
		fail(M.ShellNoTTY)
		return exitConfig
	}
	defer tty.close()

	var st shellState
	if _, err := shellView(st); err != nil {
		fail("%v", err)
		return exitConfig
	}

	sig := make(chan os.Signal, 4)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)

	first := true
	for {
		if !first {
			fmt.Fprintln(tty.out)
		}
		first = false
		if header, err := shellView(st); err != nil {
			fail("%v", err)
		} else {
			fmt.Fprintln(tty.out, header)
		}
		text, quit, err := readPrompt(tty)
		if err != nil {
			fmt.Fprintln(tty.out)
			fail("%v", err)
			return exitConfig
		}
		if quit {
			return exitOK
		}
		isCmd, body := classifyShellLine(text)
		if isCmd {
			lines, exit, err := shellDispatch(&st, body)
			for _, ln := range lines {
				fmt.Println(ln)
			}
			if err != nil {
				fail("%v", err)
			}
			if exit {
				return exitOK
			}
			continue
		}
		drainSig(sig)
		shellAsk(&st, body, sig)
	}
}

// classifyShellLine: строка на / — команда. // снимает один слэш и уходит
// модели, иначе промпт, который сам начинается со слэша, не отправить.
func classifyShellLine(text string) (isCmd bool, body string) {
	if strings.HasPrefix(text, "//") {
		return false, strings.TrimPrefix(text, "/")
	}
	if strings.HasPrefix(text, "/") {
		return true, text
	}
	return false, text
}

func shellDispatch(st *shellState, line string) ([]string, bool, error) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return nil, false, fmt.Errorf(M.ShellBadCmd, "")
	}
	name := strings.ToLower(strings.TrimPrefix(fields[0], "/"))
	arg := strings.Join(fields[1:], " ")
	switch name {
	case "exit", "quit":
		if arg != "" {
			return nil, false, fmt.Errorf(M.UnexpectedArg, arg)
		}
		return nil, true, nil
	case "help":
		if arg != "" {
			return nil, false, fmt.Errorf(M.UnexpectedArg, arg)
		}
		return []string{M.HelpShell}, false, nil
	case "clear":
		if arg != "" {
			return nil, false, fmt.Errorf(M.UnexpectedArg, arg)
		}
		if err := clearShellContext(st); err != nil {
			return nil, false, err
		}
		return []string{M.ShellCtxCleared}, false, nil
	case "mode":
		return shellModeCmd(st, arg)
	case "model":
		return shellModelCmd(st, arg)
	case "profile":
		return shellProfileCmd(st, arg)
	case "reasoning":
		return shellReasonCmd(st, arg)
	default:
		return nil, false, fmt.Errorf(M.ShellBadCmd, name)
	}
}

func shellModeCmd(st *shellState, arg string) ([]string, bool, error) {
	_, _, _, mode, err := shellLoad(*st)
	if err != nil {
		return nil, false, err
	}
	if arg == "" {
		return []string{
			M.Mode0Desc, M.ModeRDesc, M.ModeWDesc, M.ModeXDesc,
			fmt.Sprintf(M.ShellCurrent, string(mode)),
		}, false, nil
	}
	m, ok := parseMode(arg)
	if !ok {
		return nil, false, fmt.Errorf(M.BadMode, arg)
	}
	st.mode = m
	return nil, false, nil
}

func shellModelCmd(st *shellState, arg string) ([]string, bool, error) {
	_, p, cur, _, err := shellLoad(*st)
	if err != nil {
		return nil, false, err
	}
	if arg == "" {
		if len(p.Models) == 0 {
			return []string{M.NoModelsYet}, false, nil
		}
		lines := make([]string, 0, len(p.Models)+1)
		for i, m := range p.Models {
			var notes []string
			if m.ID == cur.ID {
				notes = append(notes, M.ShellMark)
			}
			if m.Disabled {
				notes = append(notes, M.MarkDisabled)
			}
			line := fmt.Sprintf("%d  %s", i+1, m.ID)
			if len(notes) > 0 {
				line += " " + strings.Join(notes, " ")
			}
			lines = append(lines, line)
		}
		lines = append(lines, fmt.Sprintf(M.ShellCurrent, cur.ID))
		return lines, false, nil
	}
	i, err := p.findModel(arg)
	if err != nil {
		return nil, false, err
	}
	st.model = p.Models[i].ID
	return nil, false, nil
}

func shellProfileCmd(st *shellState, arg string) ([]string, bool, error) {
	cf, err := loadConfigFile()
	if err != nil {
		return nil, false, err
	}
	cur, _, err := resolveProfile(&cf, st.profile)
	if err != nil {
		return nil, false, err
	}
	if arg == "" {
		lines := make([]string, 0, len(cf.Profiles)+1)
		for _, n := range profileNames(cf) {
			mark := "  "
			if n == cur {
				mark = "* "
			}
			lines = append(lines, mark+n)
		}
		lines = append(lines, fmt.Sprintf(M.ShellCurrent, cur))
		return lines, false, nil
	}
	name, _, err := resolveProfile(&cf, arg)
	if err != nil {
		return nil, false, err
	}
	if name == cur {
		st.profile = name
		return nil, false, nil
	}
	// Сессия привязана к терминалу и помнит профиль. Чужую историю -r
	// всё равно выбросит, так что стираем сразу и не тащим модель: id
	// в другом профиле может не существовать.
	if err := clearShellContext(st); err != nil {
		return nil, false, err
	}
	st.profile = name
	st.model = ""
	return []string{M.ShellCtxCleared}, false, nil
}

func shellReasonCmd(st *shellState, arg string) ([]string, bool, error) {
	_, p, m, _, err := shellLoad(*st)
	if err != nil {
		return nil, false, err
	}
	if arg == "" {
		return []string{"on", "off", fmt.Sprintf(M.ShellCurrent, shellReasonValue(p, m, st.reason))}, false, nil
	}
	switch strings.ToLower(arg) {
	case "off":
		st.reason = "off"
		return nil, false, nil
	case "on":
		lvl, ok := shellReasonLevel(p, m)
		if !ok {
			return nil, false, errors.New(M.ShellNoLevel)
		}
		st.reason = lvl
		return nil, false, nil
	default:
		return nil, false, fmt.Errorf(M.BadReasoning, arg)
	}
}

func shellLoad(st shellState) (name string, p Profile, m ModelEntry, mode ToolMode, err error) {
	cf, err := loadConfigFile()
	if err != nil {
		return
	}
	name, p, err = resolveProfile(&cf, st.profile)
	if err != nil {
		return
	}
	mode = cf.mode()
	if st.mode != "" {
		mode = st.mode
	}
	m, err = shellPickModel(p, st.model)
	return
}

func shellPickModel(p Profile, ref string) (ModelEntry, error) {
	if p.BaseURL == "" {
		return ModelEntry{}, fmt.Errorf(M.ProfileInvalid, "api-url")
	}
	if ref != "" {
		i, err := p.findModel(ref)
		if err != nil {
			return ModelEntry{}, err
		}
		return p.Models[i], nil
	}
	if err := p.validate(); err != nil {
		return ModelEntry{}, err
	}
	return p.enabledModels()[0], nil
}

func shellView(st shellState) (string, error) {
	name, p, m, mode, err := shellLoad(st)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(M.ShellHeader, name, m.ID, shellReasonPhrase(p, m, st.reason), mode), nil
}

// shellReasonLevel — что слать при /reasoning on. Явный off у модели не
// проваливается в профиль: уровень есть, просто это не уровень.
func shellReasonLevel(p Profile, m ModelEntry) (string, bool) {
	if lvl := concreteReason(m.Reasoning); lvl != "" {
		return lvl, true
	}
	if normReasoning(strings.TrimSpace(m.Reasoning)) == "" {
		if lvl := concreteReason(p.ReasoningDefault); lvl != "" {
			return lvl, true
		}
	}
	return "", false
}

func concreteReason(s string) string {
	s = normReasoning(strings.TrimSpace(s))
	if s == "" || s == "off" {
		return ""
	}
	return s
}

func shellReasonPhrase(p Profile, m ModelEntry, override string) string {
	switch shellReasonKind(p, m, override) {
	case "off":
		return M.ShellReasonOff
	case "unset":
		return M.ShellReasonUnset
	default:
		return M.ShellReasonOn
	}
}

func shellReasonValue(p Profile, m ModelEntry, override string) string {
	k := shellReasonKind(p, m, override)
	switch k {
	case "off":
		return M.ShellReasonOffVal
	case "unset":
		return M.ShellReasonUnsetVal
	default:
		return fmt.Sprintf(M.ShellReasonOnVal, k)
	}
}

func shellReasonKind(p Profile, m ModelEntry, override string) string {
	eff := override
	if eff == "" {
		eff = p.effectiveReasoning(m, "")
	}
	eff = normReasoning(eff)
	if eff == "" {
		return "unset"
	}
	if eff == "off" {
		return "off"
	}
	return eff
}

func shellArgs(st shellState, question string) []string {
	args := []string{"ask"}
	if st.resume {
		args = append(args, "-r")
	}
	if st.profile != "" {
		args = append(args, "-p", st.profile)
	}
	if st.model != "" {
		args = append(args, "-m", st.model)
	}
	if st.mode != "" {
		args = append(args, "-"+string(st.mode))
	}
	if st.reason != "" {
		args = append(args, "--reasoning", st.reason)
	}
	args = append(args, "--", question)
	return args
}

// shellAsk запускает тот же бинарник. Ctrl+C приходит и ему, и нам: если
// потомок поймал сигнал (внутри команды) и не умер, добиваем его. Шелл
// остаётся. Прерванный первый вопрос не включает -r: сессия могла не
// записаться, и следующий -r подхватил бы старую историю вкладки.
func shellAsk(st *shellState, question string, sig <-chan os.Signal) {
	drainSig(sig)
	exe, err := os.Executable()
	if err != nil {
		fail("%v", err)
		return
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	cmd, err := startClank(exe, shellArgs(*st, question))
	if err != nil {
		fail("%v", err)
		return
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if code := exitCodeOf(err); code != exitConfig || st.resume {
			st.resume = true
		}
	case <-sig:
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		<-done
		drainSig(sig)
		info(M.Interrupted)
	}
}

func exitCodeOf(err error) int {
	if err == nil {
		return exitOK
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return exitConfig
}

func clearShellContext(st *shellState) error {
	path, err := sessionPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	st.resume = false
	return nil
}

func drainSig(ch <-chan os.Signal) {
	for {
		select {
		case <-ch:
		default:
			return
		}
	}
}
