package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed dashboard
var dashFS embed.FS

// Снимок config.json на старте serve. При сохранении mtime и размер
// должны совпасть с ним. После своей записи и после «сбросить» снимок
// заменяется текущим, иначе следующее сохранение всегда конфликт.
type configSnap struct {
	exists bool
	mod    time.Time
	size   int64
}

func snapOf(path string) (configSnap, error) {
	st, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return configSnap{}, nil
	}
	if err != nil {
		return configSnap{}, err
	}
	return configSnap{exists: true, mod: st.ModTime(), size: st.Size()}, nil
}

func (a configSnap) matches(b configSnap) bool {
	if a.exists != b.exists {
		return false
	}
	if !a.exists {
		return true
	}
	return a.mod.Equal(b.mod) && a.size == b.size
}

type dashState struct {
	mu   sync.Mutex
	snap configSnap
}

type dashProfile struct {
	Name             string       `json:"name"`
	Orig             string       `json:"orig,omitempty"`
	BaseURL          string       `json:"base_url"`
	APIKey           string       `json:"api_key,omitempty"`
	Proxy            string       `json:"proxy,omitempty"`
	ReasoningDefault string       `json:"reasoning_default,omitempty"`
	ExecTimeoutSec   int          `json:"exec_timeout_sec,omitempty"`
	Created          string       `json:"created,omitempty"`
	Models           []ModelEntry `json:"models"`
}

type dashDoc struct {
	Active      string        `json:"active"`
	Mode        string        `json:"mode"`
	Language    string        `json:"language"`
	Completions []string      `json:"completions"`
	Profiles    []dashProfile `json:"profiles"`
}

type dashPut struct {
	Overwrite bool          `json:"overwrite"`
	Active    string        `json:"active"`
	Mode      string        `json:"mode"`
	Language  string        `json:"language"`
	Profiles  []dashProfile `json:"profiles"`
}

type dashFieldError struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

func dashView(cf ConfigFile) dashDoc {
	names := make([]string, 0, len(cf.Profiles))
	for name := range cf.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	doc := dashDoc{
		Active:      cf.Active,
		Mode:        string(cf.mode()),
		Language:    cf.Language,
		Completions: cf.Completions,
		Profiles:    make([]dashProfile, 0, len(names)),
	}
	if doc.Completions == nil {
		doc.Completions = []string{}
	}
	for _, name := range names {
		p := cf.Profiles[name]
		models := p.Models
		if models == nil {
			models = []ModelEntry{}
		}
		doc.Profiles = append(doc.Profiles, dashProfile{
			Name:             name,
			Orig:             name,
			BaseURL:          p.BaseURL,
			APIKey:           p.APIKey,
			Proxy:            p.Proxy,
			ReasoningDefault: p.ReasoningDefault,
			ExecTimeoutSec:   p.ExecTimeoutSec,
			Created:          p.Created,
			Models:           models,
		})
	}
	return doc
}

// dashReasoningOK — пусто можно (дефолт). Иначе те же запреты, что у CLI.
func dashReasoningOK(v string) bool {
	if strings.TrimSpace(v) == "" {
		return true
	}
	return checkReasoningValue(v) == nil
}

func validateDash(in dashPut) []dashFieldError {
	var errs []dashFieldError
	names := map[string]bool{}
	origs := map[string]bool{}
	switch strings.ToUpper(strings.TrimSpace(in.Mode)) {
	case "", "0", "R", "W", "X":
	default:
		errs = append(errs, dashFieldError{Path: "mode", Message: fmt.Sprintf(M.BadMode, in.Mode)})
	}
	switch strings.ToLower(strings.TrimSpace(in.Language)) {
	case "", "auto", "ru", "en":
	default:
		errs = append(errs, dashFieldError{Path: "language", Message: fmt.Sprintf(M.LangBadArg, in.Language)})
	}
	for i, p := range in.Profiles {
		name := strings.TrimSpace(p.Name)
		base := "profiles." + strconv.Itoa(i)
		if name == "" {
			errs = append(errs, dashFieldError{Path: base + ".name", Message: fmt.Sprintf(M.NeedProfileName, "serve-dashboard")})
		} else if names[name] {
			errs = append(errs, dashFieldError{Path: base + ".name", Message: fmt.Sprintf(M.ProfileExists, name)})
		} else {
			names[name] = true
		}
		if orig := strings.TrimSpace(p.Orig); orig != "" {
			if origs[orig] {
				errs = append(errs, dashFieldError{Path: base + ".name", Message: fmt.Sprintf(M.ProfileExists, orig)})
			}
			origs[orig] = true
		}
		if strings.TrimSpace(p.BaseURL) == "" {
			errs = append(errs, dashFieldError{Path: base + ".base_url", Message: fmt.Sprintf(M.NeedValueFor, "--api-url")})
		}
		if !dashReasoningOK(p.ReasoningDefault) {
			errs = append(errs, dashFieldError{Path: base + ".reasoning_default", Message: fmt.Sprintf(M.BadReasoning, p.ReasoningDefault)})
		}
		if p.ExecTimeoutSec < 0 {
			errs = append(errs, dashFieldError{Path: base + ".exec_timeout_sec", Message: M.BadTimeout})
		}
		ids := map[string]bool{}
		for j, m := range p.Models {
			mb := base + ".models." + strconv.Itoa(j)
			id := strings.TrimSpace(m.ID)
			if id == "" {
				errs = append(errs, dashFieldError{Path: mb + ".id", Message: fmt.Sprintf(M.NeedModelID, "edit")})
			} else if ids[id] {
				errs = append(errs, dashFieldError{Path: mb + ".id", Message: fmt.Sprintf(M.ModelExists, id)})
			} else {
				ids[id] = true
			}
			if !dashReasoningOK(m.Reasoning) {
				errs = append(errs, dashFieldError{Path: mb + ".reasoning", Message: fmt.Sprintf(M.BadReasoning, m.Reasoning)})
			}
			if m.Context < 0 {
				errs = append(errs, dashFieldError{Path: mb + ".context", Message: fmt.Sprintf(M.BadContext, strconv.Itoa(m.Context))})
			}
		}
	}
	active := strings.TrimSpace(in.Active)
	if active != "" && !names[active] {
		errs = append(errs, dashFieldError{Path: "active", Message: fmt.Sprintf(M.DashBadActive, active)})
	}
	return errs
}

// applyDash собирает конфиг к записи. completions всегда с диска.
// created существующего профиля (по orig) тоже с диска; у нового — now.
func applyDash(disk ConfigFile, in dashPut, now string) (ConfigFile, []dashFieldError) {
	if errs := validateDash(in); len(errs) > 0 {
		return ConfigFile{}, errs
	}
	out := ConfigFile{
		Completions: disk.Completions,
		Profiles:    map[string]Profile{},
	}
	switch strings.ToUpper(strings.TrimSpace(in.Mode)) {
	case "", "0":
		out.Mode = Mode0
	case "R":
		out.Mode = ModeR
	case "W":
		out.Mode = ModeW
	case "X":
		out.Mode = ModeX
	}
	switch strings.ToLower(strings.TrimSpace(in.Language)) {
	case "", "auto":
		out.Language = ""
	case "ru":
		out.Language = "ru"
	case "en":
		out.Language = "en"
	}
	for _, p := range in.Profiles {
		name := strings.TrimSpace(p.Name)
		created := now
		if orig := strings.TrimSpace(p.Orig); orig != "" {
			if old, ok := disk.Profiles[orig]; ok && old.Created != "" {
				created = old.Created
			}
		}
		models := make([]ModelEntry, len(p.Models))
		for i, m := range p.Models {
			models[i] = ModelEntry{
				ID:        strings.TrimSpace(m.ID),
				Name:      strings.TrimSpace(m.Name),
				Tools:     m.Tools,
				Vision:    m.Vision,
				Reasoning: normReasoning(strings.TrimSpace(m.Reasoning)),
				Context:   m.Context,
				Disabled:  m.Disabled,
			}
		}
		out.Profiles[name] = Profile{
			BaseURL:          normalizeBaseURL(p.BaseURL),
			APIKey:           strings.TrimSpace(p.APIKey),
			Proxy:            strings.TrimSpace(p.Proxy),
			ReasoningDefault: normReasoning(strings.TrimSpace(p.ReasoningDefault)),
			ExecTimeoutSec:   p.ExecTimeoutSec,
			Created:          created,
			Models:           models,
		}
	}
	out.Active = strings.TrimSpace(in.Active)
	return out, nil
}

// backupConfig копирует текущий файл в config.json.ГГГГММДДТЧЧММСС.bak.
// Миграционный config.json.bak не трогает. Файла нет — копировать нечего.
func backupConfig(path string, now time.Time) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	stamp := now.Format("20060102T150405")
	bak := path + "." + stamp + ".bak"
	for n := 2; ; n++ {
		if _, err := os.Stat(bak); errors.Is(err, os.ErrNotExist) {
			break
		} else if err != nil {
			return "", err
		}
		bak = path + "." + stamp + "-" + strconv.Itoa(n) + ".bak"
	}
	if err := os.WriteFile(bak, data, 0600); err != nil {
		return "", err
	}
	return bak, nil
}

const dashLockName = "serve-dashboard.pid"

func dashboardLockPath() (string, error) {
	dir, err := clankDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(dir, dashLockName), nil
}

func readLockPID(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}

// acquireDashboardLock — O_EXCL. Живой pid в файле: ошибка с этим pid.
// Мёртвый или битый — снимаем и занимаем сами.
func acquireDashboardLock(path string) (func(), error) {
	for range 2 {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			_, werr := fmt.Fprintf(f, "%d\n", os.Getpid())
			cerr := f.Close()
			if werr != nil || cerr != nil {
				os.Remove(path)
				if werr != nil {
					return nil, werr
				}
				return nil, cerr
			}
			return func() { releaseDashboardLock(path) }, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		pid, rerr := readLockPID(path)
		if rerr == nil && processAlive(pid) {
			return nil, fmt.Errorf(M.DashRunning, pid)
		}
		os.Remove(path)
	}
	return nil, fmt.Errorf(M.DashRunning, 0)
}

func releaseDashboardLock(path string) {
	pid, err := readLockPID(path)
	if err != nil || pid != os.Getpid() {
		return
	}
	os.Remove(path)
}

var cssImport = regexp.MustCompile(`^@import\s+"([^"]+)"\s*;\s*$`)

// inlineCSS разворачивает @import, как просит kit.css: браузер получает один файл.
func inlineCSS(file string, read func(string) ([]byte, error), seen map[string]bool) (string, error) {
	if seen[file] {
		return "", fmt.Errorf("css import cycle: %s", file)
	}
	seen[file] = true
	data, err := read(file)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for line := range strings.SplitSeq(string(data), "\n") {
		m := cssImport.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			b.WriteString(line)
			b.WriteByte('\n')
			continue
		}
		part, err := inlineCSS(path.Join(path.Dir(file), m[1]), read, seen)
		if err != nil {
			return "", err
		}
		b.WriteString(part)
		if !strings.HasSuffix(part, "\n") {
			b.WriteByte('\n')
		}
	}
	return b.String(), nil
}

func inlineKitCSS() (string, error) {
	return inlineCSS("dashboard/kit/kit.css", dashFS.ReadFile, map[string]bool{})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func (d *dashState) serveIndex(w http.ResponseWriter, r *http.Request) {
	data, err := dashFS.ReadFile("dashboard/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	lang := string(detectLang())
	if cf, err := loadConfigFile(); err == nil {
		lang = string(resolveLang(cf.Language))
	}
	html := strings.Replace(string(data), `var dashLang = "en";`, `var dashLang = "`+lang+`";`, 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, html)
}

func (d *dashState) serveConfig(w http.ResponseWriter, r *http.Request) {
	cf, err := loadConfigFile()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, dashView(cf))
}

func (d *dashState) saveConfig(w http.ResponseWriter, r *http.Request) {
	var in dashPut
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	disk, err := loadConfigFile()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	now := time.Now()
	next, errs := applyDash(disk, in, now.Format(time.RFC3339))
	if len(errs) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": errs})
		return
	}
	path, err := configPath()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	cur, err := snapOf(path)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if !in.Overwrite && !d.snap.matches(cur) {
		writeJSON(w, http.StatusConflict, map[string]bool{"conflict": true})
		return
	}
	if _, err := backupConfig(path, now); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if _, err := updateConfig(func(cf *ConfigFile) error {
		*cf = next
		return nil
	}); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	fresh, err := snapOf(path)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	d.snap = fresh
	writeJSON(w, http.StatusOK, dashView(next))
}

func (d *dashState) discardConfig(w http.ResponseWriter, r *http.Request) {
	path, err := configPath()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	cur, err := snapOf(path)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	d.mu.Lock()
	d.snap = cur
	d.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

// dashImported — то, что дашборд кладёт в строку таблицы из /v1/models.
// Поля ставятся только если провайдер их прислал: нет default_effort —
// reasoning пустой, нет context_length — context 0.
type dashImported struct {
	ID        string `json:"id"`
	Name      string `json:"name,omitempty"`
	Tools     bool   `json:"tools"`
	Vision    bool   `json:"vision"`
	Reasoning string `json:"reasoning,omitempty"`
	Context   int    `json:"context,omitempty"`
}

func importedFromRemote(m remoteModel) (dashImported, bool) {
	id := strings.TrimSpace(m.ID)
	if id == "" || !m.textOutput() {
		return dashImported{}, false
	}
	out := dashImported{
		ID:      id,
		Name:    strings.TrimSpace(m.Name),
		Tools:   containsString(m.SupportedParameters, "tools"),
		Vision:  containsString(m.Architecture.InputModalities, "image"),
		Context: m.ContextLength,
	}
	if out.Context < 0 {
		out.Context = 0
	}
	if m.Reasoning != nil && strings.TrimSpace(m.Reasoning.DefaultEffort) != "" {
		out.Reasoning = normReasoning(m.Reasoning.DefaultEffort)
	}
	return out, true
}

func (d *dashState) importModels(w http.ResponseWriter, r *http.Request) {
	var in struct {
		BaseURL string `json:"base_url"`
		APIKey  string `json:"api_key"`
		Proxy   string `json:"proxy"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if strings.TrimSpace(in.BaseURL) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf(M.NeedValueFor, "--api-url")})
		return
	}
	list, err := listModels(Profile{
		BaseURL: normalizeBaseURL(in.BaseURL),
		APIKey:  strings.TrimSpace(in.APIKey),
		Proxy:   strings.TrimSpace(in.Proxy),
	})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	out := []dashImported{}
	seen := map[string]bool{}
	for _, m := range list {
		item, ok := importedFromRemote(m)
		if !ok || seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		out = append(out, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": out})
}

func dashHandler(d *dashState, css string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", d.serveIndex)
	mux.HandleFunc("GET /app.js", func(w http.ResponseWriter, r *http.Request) {
		serveEmbed(w, "dashboard/app.js", "application/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /kit.js", func(w http.ResponseWriter, r *http.Request) {
		serveEmbed(w, "dashboard/kit/kit.js", "application/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /kit.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.WriteString(w, css)
	})
	mux.HandleFunc("GET /api/config", d.serveConfig)
	mux.HandleFunc("POST /api/config", d.saveConfig)
	mux.HandleFunc("POST /api/config/discard", d.discardConfig)
	mux.HandleFunc("POST /api/models", d.importModels)
	return mux
}

func serveEmbed(w http.ResponseWriter, name, ctype string) {
	data, err := dashFS.ReadFile(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func cmdConfigServe(args []string) int {
	host, port := "localhost", "26000"
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help" || a == "help":
			fmt.Fprintln(os.Stderr, M.HelpConfigServe)
			return exitOK
		case a == "--host" || strings.HasPrefix(a, "--host="):
			v, ok, err := flagValue(args, &i, "", "--host")
			if err != nil {
				fail("%v", err)
				return exitConfig
			}
			if !ok || strings.TrimSpace(v) == "" {
				fail(M.NeedValueFor, "--host")
				return exitConfig
			}
			host = strings.TrimSpace(v)
		case a == "--port" || strings.HasPrefix(a, "--port="):
			v, ok, err := flagValue(args, &i, "", "--port")
			if err != nil {
				fail("%v", err)
				return exitConfig
			}
			if !ok {
				fail(M.NeedValueFor, "--port")
				return exitConfig
			}
			n, nerr := strconv.Atoi(strings.TrimSpace(v))
			if nerr != nil || n < 1 || n > 65535 {
				fail(M.DashBadPort, v)
				return exitConfig
			}
			port = strconv.Itoa(n)
		default:
			fail(M.UnexpectedArg, a)
			fmt.Fprintln(os.Stderr, M.HelpConfigServe)
			return exitConfig
		}
	}

	lockPath, err := dashboardLockPath()
	if err != nil {
		fail("%v", err)
		return exitConfig
	}
	release, err := acquireDashboardLock(lockPath)
	if err != nil {
		fail("%v", err)
		return exitConfig
	}
	defer release()

	cfgPath, err := configPath()
	if err != nil {
		fail("%v", err)
		return exitConfig
	}
	snap, err := snapOf(cfgPath)
	if err != nil {
		fail("%v", err)
		return exitConfig
	}
	css, err := inlineKitCSS()
	if err != nil {
		fail("%v", err)
		return exitConfig
	}
	state := &dashState{snap: snap}
	srv := &http.Server{
		Addr:              net.JoinHostPort(host, port),
		Handler:           dashHandler(state, css),
		ReadHeaderTimeout: 10 * time.Second,
	}
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		fail(M.DashListen, srv.Addr, err)
		return exitConfig
	}
	fmt.Fprintf(os.Stderr, M.DashStarted+"\n", "http://"+host+":"+port)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
	}()
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fail("%v", err)
		return exitAPI
	}
	return exitOK
}
