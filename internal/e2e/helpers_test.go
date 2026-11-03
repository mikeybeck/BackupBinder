package e2e_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"backupbinder/internal/agent"
	"backupbinder/internal/app"
	"backupbinder/internal/fail"
)

type harness struct {
	t    *testing.T
	app  *app.App
	home string
}

func openHarness(t *testing.T) *harness {
	t.Helper()
	home := t.TempDir()
	application, err := app.Open(home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { application.Close() })
	return &harness{t: t, app: application, home: home}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func (h *harness) call(name string, argv ...string) map[string]any {
	h.t.Helper()
	parsed, err := agent.Parse(name, argv)
	if err != nil {
		h.t.Fatalf("%s parse: %v\nargv=%v", name, err, argv)
	}
	out, err := agent.Execute(h.app, name, parsed)
	if err != nil {
		if fe, ok := err.(*fail.Error); ok {
			return map[string]any{
				"ok": false,
				"error": map[string]any{
					"code":    fe.Code,
					"message": fe.Message,
					"step":    fe.Step,
					"hint":    fe.Hint,
				},
			}
		}
		h.t.Fatalf("%s execute: %v", name, err)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		h.t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		h.t.Fatal(err, string(raw))
	}
	return decoded
}

func (h *harness) mustOK(name string, argv ...string) map[string]any {
	h.t.Helper()
	out := h.call(name, argv...)
	if out["ok"] != true {
		h.t.Fatalf("%s failed: %#v\nargv=%v", name, out["error"], argv)
	}
	return out
}

func (h *harness) mustFail(code, name string, argv ...string) map[string]any {
	h.t.Helper()
	out := h.call(name, argv...)
	if out["ok"] == true {
		h.t.Fatalf("%s unexpectedly succeeded: %#v", name, out)
	}
	errObj, _ := out["error"].(map[string]any)
	if code != "" && asString(errObj["code"]) != code {
		h.t.Fatalf("%s error %#v, want code %s", name, out["error"], code)
	}
	return out
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func asMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func asSlice(v any) []any {
	s, _ := v.([]any)
	return s
}

func writeSite(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func finishSetupReady(h *harness, id, root string, opts ...string) {
	h.t.Helper()
	name := id
	noDatabase := true
	for i := 0; i < len(opts); i++ {
		switch opts[i] {
		case "--name":
			i++
			name = opts[i]
		case "--database":
			noDatabase = false
		}
	}
	out := h.mustOK("setup", "--path", root, "--name", name, "--id", id)
	if asString(out["phase"]) == "ready" {
		return
	}
	h.mustOK("setup", "--id", id, "--root", root, "--name", name)
	if noDatabase {
		h.mustOK("setup", "--id", id, "--root", root, "--no-database")
	} else {
		h.mustOK("setup", "--id", id, "--root", root, "--database")
	}
	h.mustOK("setup", "--id", id, "--root", root, "--remote", "none")
	h.mustOK("setup", "--id", id, "--root", root, "--no-schedule")
	ready := h.mustOK("setup", "--id", id, "--root", root, "--no-backup")
	if asString(ready["phase"]) != "ready" {
		h.t.Fatalf("setup not ready: %#v", ready)
	}
}

func jsonHas(raw []byte, needle string) bool {
	return strings.Contains(string(raw), needle)
}
