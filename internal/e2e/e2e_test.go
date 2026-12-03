package e2e_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"backupbinder/internal/app"
	"backupbinder/internal/fail"
)

// End-to-end coverage of the agent/CLI contract: setup → backup → verify →
// restore, plus safety refusals and failure reporting. These tests call the
// same Parse + Execute path as backupbinder CLI and MCP.

func TestE2EFilesOnlyBackupRestore(t *testing.T) {
	h := openHarness(t)
	root := filepath.Join(h.home, "notes")
	writeSite(t, root, map[string]string{
		"readme.txt": "hello",
		"sub/a.txt":  "nested",
	})

	finishSetupReady(h, "notes", root, "--name", "Notes")

	identified := h.mustOK("identify", "--query", "Notes")
	matches := asSlice(identified["matches"])
	if len(matches) != 1 {
		t.Fatalf("identify matches %#v", identified)
	}
	match := asMap(matches[0])
	if asString(match["id"]) != "notes" || asString(match["root"]) != root {
		t.Fatalf("identify %#v", match)
	}

	inspected := h.mustOK("inspect_site", "--id", "notes")
	site := asMap(inspected["site"])
	if asString(site["adapter"]) != "files" {
		t.Fatalf("adapter %#v", site)
	}
	sources := asSlice(site["sources"])
	for _, raw := range sources {
		src := asMap(raw)
		if asString(src["kind"]) == "database" {
			t.Fatal("files-only site kept a database source")
		}
	}

	backup := h.mustOK("create_backup", "--id", "notes", "--root", root)
	snapshot := asMap(backup["snapshot"])
	runID := asString(snapshot["run_id"])
	if runID == "" || asString(snapshot["restic_snapshot_id"]) == "" {
		t.Fatalf("snapshot %#v", snapshot)
	}
	if jsonHas(mustJSON(t, backup), "fixture-password") || jsonHas(mustJSON(t, backup), "super-secret") {
		t.Fatal("backup response leaked a secret")
	}

	verified := h.mustOK("verify_backup", "--id", "notes", "--run", runID)
	if verified["readable"] != true || asString(verified["restic_check"]) != "passed" || verified["manifest_present"] != true {
		t.Fatalf("verify %#v", verified)
	}

	listed := h.mustOK("list_backups", "--id", "notes")
	backups := asSlice(listed["backups"])
	if len(backups) != 1 {
		t.Fatalf("list_backups %#v", listed)
	}

	tested := h.mustOK("test_restore", "--id", "notes", "--root", root, "--run", runID)
	if tested["files_match"] != true || tested["live_site_untouched"] != true {
		t.Fatalf("test_restore %#v", tested)
	}
	if asString(tested["restore_confidence"]) == "" || asString(tested["restore_confidence"]) == "never" {
		t.Fatalf("restore confidence %#v", tested["restore_confidence"])
	}
	drillReport := asString(tested["drill_report"])
	if drillReport == "" {
		t.Fatal("test_restore missing drill_report")
	}
	latestDrill := filepath.Join(h.home, "drills", "notes", "latest.json")
	rawDrill, err := os.ReadFile(latestDrill)
	if err != nil {
		t.Fatal(err)
	}
	var drill map[string]any
	if err := json.Unmarshal(rawDrill, &drill); err != nil {
		t.Fatal(err)
	}
	if asString(drill["schema"]) != "backupbinder.drill/v1" || asString(drill["outcome"]) != "pass" {
		t.Fatalf("drill report %#v", drill)
	}
	attestation := asMap(drill["restic_attestation"])
	if asString(attestation["snapshot_id"]) == "" {
		t.Fatalf("restic attestation %#v", attestation)
	}
	inspectedAfter := h.mustOK("inspect_site", "--id", "notes")
	latest := asMap(inspectedAfter["latest_drill"])
	if asString(latest["outcome"]) != "pass" {
		t.Fatalf("inspect latest_drill %#v", inspectedAfter["latest_drill"])
	}
	scratch := asString(tested["scratch"])
	if _, err := os.Stat(filepath.Join(scratch, "files", "readme.txt")); err != nil {
		t.Fatal(err)
	}
	live := mustRead(t, filepath.Join(root, "readme.txt"))
	if live != "hello" {
		t.Fatal("test_restore changed the live site")
	}

	restoreScratch := filepath.Join(h.home, "restore-scratch")
	if err := os.MkdirAll(restoreScratch, 0o755); err != nil {
		t.Fatal(err)
	}
	restored := h.mustOK("restore_backup", "--id", "notes", "--root", root, "--scratch", restoreScratch)
	if asString(restored["scratch"]) != restoreScratch {
		t.Fatalf("restore scratch %#v", restored)
	}
	if _, err := os.Stat(filepath.Join(restoreScratch, "files", "sub", "a.txt")); err != nil {
		t.Fatal(err)
	}

	h.mustFail("wrong_site", "create_backup", "--id", "notes", "--root", "/tmp")
	h.mustFail("restore_refused", "restore_backup", "--id", "notes", "--root", root, "--scratch", root)
}

func TestE2EWordPressFixtureContract(t *testing.T) {
	h := openHarness(t)
	root := filepath.Join(moduleRoot(t), "fixtures", "wordpress-site")
	before := mustRead(t, filepath.Join(root, "wp-content", "uploads", "2024", "note.txt"))

	finishSetupReady(h, "fixture-wordpress", root, "--name", "Fixture WordPress", "--database")

	discovered := h.mustOK("discover_site", "--path", root)
	detected := asMap(discovered["detected"])
	if asString(detected["wordpress"]) == "" {
		t.Fatalf("detected %#v", detected)
	}

	backup := h.mustOK("create_backup", "--id", "fixture-wordpress", "--root", root)
	captured := asMap(backup["captured"])
	files := asMap(captured["files"])
	for _, raw := range asSlice(files["inventory"]) {
		item := asMap(raw)
		path := asString(item["path"])
		if strings.Contains(path, "node_modules") || strings.Contains(path, "cache") || strings.Contains(path, "upgrade") {
			t.Fatalf("junk captured: %s", path)
		}
	}
	database := asMap(captured["database"])
	if asString(database["method"]) != "sql_file" || database["importable"] != true {
		t.Fatalf("database %#v", database)
	}
	if jsonHas(mustJSON(t, backup), "fixture-password") {
		t.Fatal("backup leaked fixture password")
	}
	if mustRead(t, filepath.Join(root, "wp-content", "uploads", "2024", "note.txt")) != before {
		t.Fatal("backup changed the live fixture")
	}

	runID := asString(asMap(backup["snapshot"])["run_id"])
	h.mustOK("verify_backup", "--id", "fixture-wordpress", "--run", runID)
	tested := h.mustOK("test_restore", "--id", "fixture-wordpress", "--root", root, "--run", runID)
	if tested["files_match"] != true || tested["database_importable"] != true || tested["live_site_untouched"] != true {
		t.Fatalf("test_restore %#v", tested)
	}
	if _, err := os.Stat(filepath.Join(asString(tested["scratch"]), "files", "wp-content", "uploads", "2024", "note.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(asString(tested["scratch"]), "files", "node_modules")); !os.IsNotExist(err) {
		t.Fatal("node_modules was restored")
	}

	h.mustFail("restore_refused", "restore_backup", "--id", "fixture-wordpress", "--root", root, "--scratch", root)
	h.mustFail("restore_refused", "restore_backup", "--id", "fixture-wordpress", "--root", root, "--scratch", filepath.Dir(root))

	other := filepath.Join(h.home, "other-site")
	writeSite(t, other, map[string]string{"x.txt": "x"})
	finishSetupReady(h, "other-site", other, "--name", "Other")
	h.mustFail("restore_refused", "restore_backup", "--id", "fixture-wordpress", "--root", root, "--scratch", other)

	registry, err := os.ReadFile(filepath.Join(h.home, "registry.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(registry), "fixture-password") {
		t.Fatal("registry stored the database password")
	}
}

func TestE2ESetupSafetyAndOrder(t *testing.T) {
	h := openHarness(t)
	root := filepath.Join(h.home, "ordered")
	writeSite(t, root, map[string]string{"a.txt": "a"})

	first := h.mustOK("setup", "--path", root)
	id := asString(first["site_id"])
	if id == "" || asString(first["phase"]) != "confirm" {
		t.Fatalf("first setup %#v", first)
	}
	next := asMap(first["next"])
	if asString(next["step"]) != "name" {
		t.Fatalf("next %#v", next)
	}

	h.mustFail("wrong_site", "setup", "--id", id, "--name", "NoRoot")
	h.mustFail("bad_command", "setup", "--id", id, "--root", root, "--backup")
	h.mustFail("bad_command", "setup", "--id", id, "--root", root, "--remote", "none")

	h.mustOK("setup", "--id", id, "--root", root, "--name", "Ordered")
	h.mustFail("bad_command", "setup", "--id", id, "--root", root, "--no-schedule")
	h.mustOK("setup", "--id", id, "--root", root, "--no-database")
	h.mustOK("setup", "--id", id, "--root", root, "--remote", "none")
	h.mustOK("setup", "--id", id, "--root", root, "--no-schedule")
	h.mustFail("wrong_site", "setup", "--id", id, "--no-backup")
	ready := h.mustOK("setup", "--id", id, "--root", root, "--no-backup")
	if asString(ready["phase"]) != "ready" {
		t.Fatalf("ready %#v", ready)
	}

	// Relative path from module root should reuse the same site.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	if err := os.Chdir(h.home); err != nil {
		t.Fatal(err)
	}
	rel := h.mustOK("setup", "--path", "ordered")
	if asString(rel["site_id"]) != id || rel["reused"] != true {
		t.Fatalf("relative reuse %#v", rel)
	}
}

func TestE2EUnreachableDatabaseExplainsFailure(t *testing.T) {
	h := openHarness(t)
	root := filepath.Join(moduleRoot(t), "fixtures", "unreachable-db")
	finishSetupReady(h, "unreachable-db", root, "--name", "Unreachable", "--database")

	failed := h.mustFail("step_failed", "create_backup", "--id", "unreachable-db", "--root", root)
	errObj := asMap(failed["error"])
	if asString(errObj["step"]) != "database_dump" {
		t.Fatalf("error %#v", errObj)
	}
	if jsonHas(mustJSON(t, failed), "super-secret-db-pass") {
		t.Fatal("failure leaked the database password")
	}

	explained := h.mustOK("explain_failure", "--id", "unreachable-db")
	failure := asMap(explained["failure"])
	if asString(failure["step"]) != "database_dump" {
		t.Fatalf("explain %#v", explained)
	}
	if jsonHas(mustJSON(t, explained), "super-secret-db-pass") {
		t.Fatal("explain_failure leaked the database password")
	}
	matches, _ := filepath.Glob(filepath.Join(h.home, "secrets", "mysqldump-*.cnf"))
	if len(matches) != 0 {
		t.Fatal("mysqldump defaults file was left behind")
	}
}

func TestE2ERestoreDrill(t *testing.T) {
	h := openHarness(t)
	root := filepath.Join(h.home, "drill-site")
	writeSite(t, root, map[string]string{"note.txt": "drill"})
	finishSetupReady(h, "drill-site", root, "--name", "Drill Site")

	h.mustOK("create_backup", "--id", "drill-site", "--root", root)
	set := h.mustOK("set_drill", "--id", "drill-site", "--root", root, "--cron", "0 5 * * *", "--enabled", "--webhook-url", "https://example.com/drill")
	drill := asMap(set["drill"])
	schedule := asMap(drill["schedule"])
	if schedule["enabled"] != true || asString(schedule["cron"]) != "0 5 * * *" {
		t.Fatalf("set_drill %#v", set)
	}
	if asString(drill["webhook_url"]) != "https://example.com/drill" {
		t.Fatalf("webhook %#v", set)
	}

	// Force a due slot: write last_slot clear via set_drill enabled stays; call run_scheduled at 05:00 local.
	now := time.Date(2026, 3, 15, 5, 0, 0, 0, time.Local)
	application, err := app.Open(h.home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { application.Close() })
	out, err := application.RunScheduled(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Drills.Ran) != 1 || !out.Drills.Ran[0].OK {
		t.Fatalf("scheduled drills %#v", out.Drills)
	}

	inspected := h.mustOK("inspect_site", "--id", "drill-site")
	latest := asMap(inspected["latest_drill"])
	if asString(latest["outcome"]) != "pass" || latest["ok"] != true {
		t.Fatalf("latest_drill %#v", inspected["latest_drill"])
	}
	cleared := h.mustOK("set_drill", "--id", "drill-site", "--root", root, "--webhook-url", "")
	if asString(asMap(cleared["drill"])["webhook_url"]) != "" {
		t.Fatalf("clear webhook %#v", cleared)
	}
}

func TestE2ECompareScheduleAndRetention(t *testing.T) {
	h := openHarness(t)
	root := filepath.Join(h.home, "versions")
	writeSite(t, root, map[string]string{"v.txt": "one"})
	finishSetupReady(h, "versions", root, "--name", "Versions")

	first := h.mustOK("create_backup", "--id", "versions", "--root", root)
	firstRun := asString(asMap(first["snapshot"])["run_id"])
	if err := os.WriteFile(filepath.Join(root, "extra.txt"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	second := h.mustOK("create_backup", "--id", "versions", "--root", root)
	secondRun := asString(asMap(second["snapshot"])["run_id"])

	compared := h.mustOK("compare_backups", "--id", "versions", "--left", firstRun, "--right", secondRun)
	added := asSlice(compared["added"])
	if len(added) != 1 || asString(added[0]) != "extra.txt" {
		t.Fatalf("compare %#v", compared)
	}

	scheduled := h.mustOK("set_schedule", "--id", "versions", "--root", root, "--cron", "15 3 * * *", "--enabled", "false")
	schedule := asMap(scheduled["schedule"])
	if schedule["enabled"] != false || asString(schedule["cron"]) != "15 3 * * *" {
		t.Fatalf("schedule %#v", scheduled)
	}
	enabled := h.mustOK("set_schedule", "--id", "versions", "--root", root, "--enabled")
	if asMap(enabled["schedule"])["enabled"] != true {
		t.Fatalf("enable %#v", enabled)
	}

	retained := h.mustOK("set_retention", "--id", "versions", "--root", root, "--keep-daily", "7", "--keep-weekly", "4")
	retention := asMap(retained["retention"])
	if retention["keep_daily"] != float64(7) || retention["keep_weekly"] != float64(4) {
		t.Fatalf("retention %#v", retained)
	}
	h.mustOK("apply_retention", "--id", "versions", "--root", root)
}

func TestE2EDoctorAndAgentCatalog(t *testing.T) {
	h := openHarness(t)
	doctor := h.mustOK("doctor")
	if doctor["ready"] != true {
		t.Fatalf("doctor %#v", doctor)
	}
	tools := asSlice(doctor["tools"])
	names := map[string]bool{}
	listed := map[string]bool{}
	for _, raw := range tools {
		tool := asMap(raw)
		name := asString(tool["name"])
		listed[name] = true
		names[name] = tool["found"] == true
	}
	if !names["restic"] {
		t.Fatalf("restic missing from doctor %#v", doctor)
	}
	for _, name := range []string{"mysqldump", "wp"} {
		if !listed[name] {
			t.Fatalf("%s missing from doctor tools %#v", name, doctor)
		}
	}

	catalog := h.mustOK("agent")
	if asString(catalog["instructions"]) == "" {
		t.Fatal("agent instructions missing")
	}
	commands := asSlice(catalog["commands"])
	want := map[string]bool{
		"setup": true, "identify": true, "create_backup": true,
		"verify_backup": true, "test_restore": true, "restore_backup": true,
		"set_drill": true, "run_scheduled": true,
	}
	for _, raw := range commands {
		cmd := asMap(raw)
		delete(want, asString(cmd["name"]))
	}
	if len(want) != 0 {
		t.Fatalf("catalog missing %#v", want)
	}
}

func TestE2ESecretsRejectedInSiteFile(t *testing.T) {
	h := openHarness(t)
	root := filepath.Join(h.home, "secret-site")
	writeSite(t, root, map[string]string{"a.txt": "a"})
	finishSetupReady(h, "secret-site", root, "--name", "Secret Site")

	path := filepath.Join(h.home, "sites", "secret-site.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var site map[string]any
	if err := json.Unmarshal(raw, &site); err != nil {
		t.Fatal(err)
	}
	sources := asSlice(site["sources"])
	sources = append(sources, map[string]any{
		"id": "database", "kind": "database", "engine": "mysql",
		"name": "x", "user": "u", "host": "h", "password": "SHOULD-NOT-ACCEPT",
	})
	site["sources"] = sources
	encoded, err := json.MarshalIndent(site, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	// Ensure the file is newer than the registry row so Open reloads it.
	time.Sleep(10 * time.Millisecond)
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := h.app.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := app.Open(h.home)
	if err == nil {
		again.Close()
		t.Fatal("Open accepted a site file that contains a password")
	}
	if fe, ok := err.(*fail.Error); !ok || fe.Code != "bad_config" {
		t.Fatal(err)
	}
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
