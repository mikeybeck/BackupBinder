package agent

import (
	"strings"
	"testing"

	"backupbinder/internal/fail"
)

func TestParseFlags(t *testing.T) {
	args, err := Parse("set_schedule", []string{"--id", "demo", "--root", "/tmp/site", "--cron", "15 3 * * *", "--enabled"})
	if err != nil {
		t.Fatal(err)
	}
	if args["id"] != "demo" || args["root"] != "/tmp/site" || args["cron"] != "15 3 * * *" || args["enabled"] != true {
		t.Fatalf("%#v", args)
	}
	if _, err := Parse("set_schedule", []string{"--nope"}); err == nil {
		t.Fatal("unknown flag was accepted")
	}
	if _, err := Parse("missing", nil); err == nil {
		t.Fatal("unknown command was accepted")
	}
}

func TestParseBoolSpaceSeparatedValues(t *testing.T) {
	disabled, err := Parse("set_schedule", []string{"--id", "demo", "--root", "/tmp/site", "--cron", "0 4 * * *", "--enabled", "false"})
	if err != nil {
		t.Fatal(err)
	}
	if disabled["enabled"] != false || disabled["cron"] != "0 4 * * *" {
		t.Fatalf("disabled %#v", disabled)
	}
	enabled, err := Parse("set_database", []string{
		"--id", "demo", "--root", "/tmp/site", "--enabled", "true",
		"--name", "app", "--user", "backup", "--host", "127.0.0.1", "--password", "secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	if enabled["enabled"] != true || enabled["name"] != "app" || enabled["user"] != "backup" || enabled["host"] != "127.0.0.1" || enabled["password"] != "secret" {
		t.Fatalf("enabled %#v", enabled)
	}
	equals, err := Parse("set_schedule", []string{"--id", "demo", "--root", "/tmp/site", "--enabled=false"})
	if err != nil {
		t.Fatal(err)
	}
	if equals["enabled"] != false {
		t.Fatalf("equals %#v", equals)
	}
}

func TestExecuteRejectsIncompleteCalls(t *testing.T) {
	for _, name := range []string{"serve", "mcp", "nope"} {
		if _, err := Execute(nil, name, map[string]any{}); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
	_, err := Execute(nil, "create_backup", map[string]any{})
	fe, ok := err.(*fail.Error)
	if !ok || fe.Code != "bad_id" {
		t.Fatal(err)
	}
	_, err = Execute(nil, "compare_backups", map[string]any{"id": "demo", "left": "a"})
	fe, ok = err.(*fail.Error)
	if !ok || fe.Code != "bad_command" || !strings.Contains(fe.Message, "--right") {
		t.Fatal(err)
	}
	catalog, err := Execute(nil, "agent", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	doc, ok := catalog.(Catalog)
	if !ok || !doc.OK || len(doc.Commands) == 0 {
		t.Fatalf("%#v", catalog)
	}
}
