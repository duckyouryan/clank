package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestConfigSnapMatches(t *testing.T) {
	a := configSnap{exists: true, mod: time.Unix(10, 0), size: 4}
	if !a.matches(a) {
		t.Fatal("same snap must match")
	}
	if a.matches(configSnap{exists: true, mod: a.mod, size: 5}) {
		t.Fatal("size change is a conflict")
	}
	if a.matches(configSnap{exists: true, mod: a.mod.Add(time.Second), size: a.size}) {
		t.Fatal("mtime change is a conflict")
	}
	if a.matches(configSnap{}) {
		t.Fatal("missing file is a conflict")
	}
	if !(configSnap{}).matches(configSnap{}) {
		t.Fatal("two missing files match")
	}
}

func TestBackupConfigSkipsMigrationBak(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2027, 1, 1, 18, 42, 0, 0, time.Local)
	bak, err := backupConfig(path, now)
	if err != nil {
		t.Fatal(err)
	}
	want := path + ".20270101T184200.bak"
	if bak != want {
		t.Fatalf("bak = %s, want %s", bak, want)
	}
	if _, err := os.Stat(path + ".bak"); !os.IsNotExist(err) {
		t.Fatal("migration bak must not be created")
	}
	bak2, err := backupConfig(path, now)
	if err != nil {
		t.Fatal(err)
	}
	if bak2 != path+".20270101T184200-2.bak" {
		t.Fatalf("collision bak = %s", bak2)
	}
	missing, err := backupConfig(filepath.Join(dir, "nope.json"), now)
	if err != nil || missing != "" {
		t.Fatalf("missing file: bak=%q err=%v", missing, err)
	}
}

func TestApplyDashKeepsBookkeeping(t *testing.T) {
	applyLang(LangEN)
	disk := ConfigFile{
		Active:      "old",
		Completions: []string{"/tmp/clank.zsh"},
		Profiles: map[string]Profile{
			"old": {BaseURL: "http://x", Created: "2020-01-01T00:00:00Z", APIKey: "secret"},
		},
	}
	in := dashPut{
		Active:   "new",
		Mode:     "0",
		Language: "auto",
		Profiles: []dashProfile{{
			Name:    "new",
			Orig:    "old",
			BaseURL: "https://api.example.com/v1",
			APIKey:  " secret ",
			Models:  []ModelEntry{{ID: "m", Reasoning: "none", Tools: true}},
		}},
	}
	out, errs := applyDash(disk, in, "2027-01-01T00:00:00Z")
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	if len(out.Completions) != 1 || out.Completions[0] != "/tmp/clank.zsh" {
		t.Fatalf("completions overwritten: %+v", out.Completions)
	}
	p := out.Profiles["new"]
	if p.Created != "2020-01-01T00:00:00Z" {
		t.Fatalf("created = %s", p.Created)
	}
	if _, ok := out.Profiles["old"]; ok {
		t.Fatal("old name kept after rename")
	}
	if p.BaseURL != "https://api.example.com" {
		t.Fatalf("base_url = %s", p.BaseURL)
	}
	if p.APIKey != "secret" {
		t.Fatalf("api key = %q", p.APIKey)
	}
	if p.Models[0].Reasoning != "off" {
		t.Fatalf("reasoning = %s", p.Models[0].Reasoning)
	}
	if out.Mode != Mode0 || out.Language != "" || out.Active != "new" {
		t.Fatalf("mode/lang/active = %q %q %q", out.Mode, out.Language, out.Active)
	}

	fresh := dashPut{
		Profiles: []dashProfile{{Name: "n", BaseURL: "http://n"}},
	}
	out, errs = applyDash(disk, fresh, "2027-01-01T00:00:00Z")
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	if out.Profiles["n"].Created != "2027-01-01T00:00:00Z" {
		t.Fatalf("new profile created = %s", out.Profiles["n"].Created)
	}
	if len(out.Completions) != 1 {
		t.Fatal("completions dropped on a new profile")
	}
}

func TestValidateDashRejects(t *testing.T) {
	applyLang(LangEN)
	in := dashPut{
		Active:   "missing",
		Mode:     "yolo",
		Language: "de",
		Profiles: []dashProfile{{
			Name:             "a",
			BaseURL:          "",
			ReasoningDefault: "on",
			ExecTimeoutSec:   -1,
			Models: []ModelEntry{
				{ID: "m", Reasoning: "true", Context: -1},
				{ID: "m"},
			},
		}, {
			Name: "a",
		}},
	}
	errs := validateDash(in)
	paths := map[string]bool{}
	for _, e := range errs {
		paths[e.Path] = true
	}
	for _, p := range []string{
		"mode", "language", "active",
		"profiles.0.base_url", "profiles.0.reasoning_default", "profiles.0.exec_timeout_sec",
		"profiles.0.models.0.reasoning", "profiles.0.models.0.context", "profiles.0.models.1.id",
		"profiles.1.name",
	} {
		if !paths[p] {
			t.Errorf("missing error for %s in %+v", p, errs)
		}
	}
}

func TestDashboardLock(t *testing.T) {
	applyLang(LangEN)
	path := filepath.Join(t.TempDir(), dashLockName)
	if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := acquireDashboardLock(path); err == nil || !strings.Contains(err.Error(), strconv.Itoa(os.Getpid())) {
		t.Fatalf("live pid must block: %v", err)
	}
	os.Remove(path)
	if err := os.WriteFile(path, []byte("not-a-pid\n"), 0600); err != nil {
		t.Fatal(err)
	}
	release, err := acquireDashboardLock(path)
	if err != nil {
		t.Fatal(err)
	}
	release()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("lock file left behind")
	}
}

func TestImportedFromRemote(t *testing.T) {
	text, ok := importedFromRemote(remoteModel{
		ID:            " google/gemini ",
		Name:          "Gemini",
		ContextLength: 131072,
		Architecture: struct {
			InputModalities  []string `json:"input_modalities"`
			OutputModalities []string `json:"output_modalities"`
		}{
			InputModalities:  []string{"text", "image"},
			OutputModalities: []string{"text"},
		},
		Reasoning: &struct {
			SupportedEfforts []string `json:"supported_efforts"`
			DefaultEffort    string   `json:"default_effort"`
		}{DefaultEffort: "none"},
		SupportedParameters: []string{"tools", "temperature"},
	})
	if !ok || text.ID != "google/gemini" || !text.Tools || !text.Vision || text.Context != 131072 || text.Reasoning != "off" {
		t.Fatalf("%+v ok=%v", text, ok)
	}
	audio, ok := importedFromRemote(remoteModel{
		ID: "tts",
		Architecture: struct {
			InputModalities  []string `json:"input_modalities"`
			OutputModalities []string `json:"output_modalities"`
		}{OutputModalities: []string{"audio"}},
	})
	if ok || audio.ID != "" {
		t.Fatalf("non-text must be skipped: %+v", audio)
	}
	bare, ok := importedFromRemote(remoteModel{ID: "plain"})
	if !ok || bare.Tools || bare.Vision || bare.Reasoning != "" || bare.Context != 0 {
		t.Fatalf("missing fields must stay empty: %+v", bare)
	}
}

func TestInlineKitCSS(t *testing.T) {
	css, err := inlineKitCSS()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(css, "@import") {
		t.Fatal("import left in kit css")
	}
	if !strings.Contains(css, ".kit-btn") || !strings.Contains(css, ".kit-modal") {
		t.Fatal("inlined css is missing kit rules")
	}
}

func TestDashSaveConflictAndBackup(t *testing.T) {
	applyLang(LangEN)
	body := []byte("{\n  \"active\": \"h\",\n  \"profiles\": {\n    \"h\": {\n      \"base_url\": \"http://x\",\n      \"created\": \"2020-01-01T00:00:00Z\",\n      \"models\": [{\"id\": \"m\", \"tools\": true}]\n    }\n  }\n}\n")
	path := writeConfig(t, string(body))
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	d := &dashState{snap: configSnap{exists: true, mod: st.ModTime(), size: st.Size()}}
	if err := os.WriteFile(path, append(body, '\n'), 0600); err != nil {
		t.Fatal(err)
	}

	put := dashPut{
		Active: "h",
		Profiles: []dashProfile{{
			Name: "h", Orig: "h", BaseURL: "http://x",
			Models: []ModelEntry{{ID: "m", Tools: true}},
		}},
	}
	raw, _ := json.Marshal(put)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/config", bytes.NewReader(raw))
	d.saveConfig(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}

	put.Overwrite = true
	raw, _ = json.Marshal(put)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/config", bytes.NewReader(raw))
	d.saveConfig(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("overwrite status = %d, body %s", rec.Code, rec.Body.String())
	}
	matches, err := filepath.Glob(path + ".*.bak")
	if err != nil || len(matches) != 1 {
		t.Fatalf("baks = %v err %v", matches, err)
	}
	if _, err := os.Stat(path + ".bak"); !os.IsNotExist(err) {
		t.Fatal("migration bak appeared")
	}
	cf, err := loadConfigFile()
	if err != nil {
		t.Fatal(err)
	}
	if cf.Profiles["h"].Created != "2020-01-01T00:00:00Z" {
		t.Fatalf("created = %s", cf.Profiles["h"].Created)
	}
	if !d.snap.matches(mustSnap(t, path)) {
		t.Fatal("snap not updated after overwrite")
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/config", bytes.NewReader(raw))
	put.Overwrite = false
	raw, _ = json.Marshal(put)
	req = httptest.NewRequest(http.MethodPost, "/api/config", bytes.NewReader(raw))
	d.saveConfig(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("second save status = %d, body %s", rec.Code, rec.Body.String())
	}
}

func mustSnap(t *testing.T, path string) configSnap {
	t.Helper()
	s, err := snapOf(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
