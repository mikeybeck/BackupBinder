package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// CLI-level smoke: argv → Parse → Execute → JSON on stdout, same as the binary.
func TestCLIE2EFilesOnlyRoundTrip(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, "site")
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sub", "a.txt"), []byte("nested"), 0o644); err != nil {
		t.Fatal(err)
	}

	cliOK(t, home, "setup", "--path", root, "--name", "CLI Site", "--id", "cli-site")
	cliOK(t, home, "setup", "--id", "cli-site", "--root", root, "--name", "CLI Site")
	cliOK(t, home, "setup", "--id", "cli-site", "--root", root, "--no-database")
	cliOK(t, home, "setup", "--id", "cli-site", "--root", root, "--remote", "none")
	cliOK(t, home, "setup", "--id", "cli-site", "--root", root, "--no-schedule")
	ready := cliOK(t, home, "setup", "--id", "cli-site", "--root", root, "--no-backup")
	if ready["phase"] != "ready" {
		t.Fatalf("phase %#v", ready["phase"])
	}

	backup := cliOK(t, home, "create_backup", "--id", "cli-site", "--root", root)
	snapshot, _ := backup["snapshot"].(map[string]any)
	runID, _ := snapshot["run_id"].(string)
	if runID == "" {
		t.Fatalf("backup %#v", backup)
	}
	cliOK(t, home, "verify_backup", "--id", "cli-site", "--run", runID)
	tested := cliOK(t, home, "test_restore", "--id", "cli-site", "--root", root, "--run", runID)
	if tested["files_match"] != true || tested["live_site_untouched"] != true {
		t.Fatalf("test_restore %#v", tested)
	}
	cliFail(t, home, "wrong_site", "create_backup", "--id", "cli-site", "--root", "/tmp")
	cliFail(t, home, "restore_refused", "restore_backup", "--id", "cli-site", "--root", root, "--scratch", root)
}

func cliOK(t *testing.T, home, command string, args ...string) map[string]any {
	t.Helper()
	out := captureStdout(t, func() {
		if code := run(home, command, args); code != 0 {
			t.Fatalf("%s exit %d", command, code)
		}
	})
	var decoded map[string]any
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatal(err, out)
	}
	if decoded["ok"] != true {
		t.Fatalf("%s %#v", command, decoded)
	}
	return decoded
}

func cliFail(t *testing.T, home, code, command string, args ...string) {
	t.Helper()
	out := captureStdout(t, func() {
		if run(home, command, args) == 0 {
			t.Fatalf("%s unexpectedly succeeded", command)
		}
	})
	if !strings.Contains(out, `"code": "`+code+`"`) && !strings.Contains(out, `"code":"`+code+`"`) {
		t.Fatalf("%s want code %s, got %s", command, code, out)
	}
}
