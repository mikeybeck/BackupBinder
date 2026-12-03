package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"backupbinder/internal/model"
)

func registerNotesSite(t *testing.T, application *App, contents string) string {
	t.Helper()
	root := filepath.Join(application.Home, "site")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := application.Register(root, "Notes", "notes", true); err != nil {
		t.Fatal(err)
	}
	return root
}

func readLatestDrill(t *testing.T, application *App, siteID string) DrillReport {
	t.Helper()
	raw, err := os.ReadFile(application.latestDrillPath(siteID))
	if err != nil {
		t.Fatal(err)
	}
	var report DrillReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	return report
}

func TestSetDrillAndSiteFileRoundTrip(t *testing.T) {
	application := openTest(t)
	registerNotesSite(t, application, "x")

	enabled := true
	webhook := "https://example.com/hooks/drill"
	drill, err := application.SetDrill("notes", "30 4 * * *", &enabled, &webhook)
	if err != nil {
		t.Fatal(err)
	}
	if !drill.Schedule.Enabled || drill.Schedule.Cron != "30 4 * * *" || drill.WebhookURL != webhook {
		t.Fatalf("%#v", drill)
	}
	site, err := application.DB.GetSite("notes")
	if err != nil {
		t.Fatal(err)
	}
	if site.Drill.WebhookURL != webhook {
		t.Fatalf("%#v", site.Drill)
	}
	raw, err := os.ReadFile(application.siteFile("notes"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"webhook_url": "https://example.com/hooks/drill"`) {
		t.Fatal(string(raw))
	}

	cleared := ""
	drill, err = application.SetDrill("notes", "", nil, &cleared)
	if err != nil {
		t.Fatal(err)
	}
	if drill.WebhookURL != "" || drill.Schedule.Cron != "30 4 * * *" {
		t.Fatalf("%#v", drill)
	}
	if _, err := application.SetDrill("notes", "", nil, nil); err == nil {
		t.Fatal("expected empty set_drill to fail")
	}
	if _, err := application.SetDrill("notes", "not a cron", &enabled, nil); err == nil {
		t.Fatal("expected bad cron to fail")
	}
	bad := "ftp://example.com/hook"
	if _, err := application.SetDrill("notes", "", nil, &bad); err == nil {
		t.Fatal("expected bad webhook to fail")
	}
}

func TestSetDrillPartialUpdates(t *testing.T) {
	application := openTest(t)
	registerNotesSite(t, application, "x")

	enabled := true
	if _, err := application.SetDrill("notes", "15 3 * * *", &enabled, nil); err != nil {
		t.Fatal(err)
	}
	disabled := false
	drill, err := application.SetDrill("notes", "", &disabled, nil)
	if err != nil {
		t.Fatal(err)
	}
	if drill.Schedule.Enabled || drill.Schedule.Cron != "15 3 * * *" {
		t.Fatalf("%#v", drill)
	}
	webhook := "https://hooks.example/drill"
	drill, err = application.SetDrill("notes", "", nil, &webhook)
	if err != nil {
		t.Fatal(err)
	}
	if drill.WebhookURL != webhook || drill.Schedule.Cron != "15 3 * * *" || drill.Schedule.Enabled {
		t.Fatalf("%#v", drill)
	}
}

func TestDrillSiteFileImportPreservesLastSlot(t *testing.T) {
	application := openTest(t)
	registerNotesSite(t, application, "x")
	enabled := true
	if _, err := application.SetDrill("notes", "0 5 * * *", &enabled, nil); err != nil {
		t.Fatal(err)
	}
	site, err := application.DB.GetSite("notes")
	if err != nil {
		t.Fatal(err)
	}
	site.Drill.Schedule.LastSlot = "2026-03-15T05:00"
	if err := application.DB.SaveDrill(site.ID, site.Drill); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(application.siteFile("notes"))
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(raw), `"cron": "0 5 * * *"`, `"cron": "30 5 * * *"`, 1)
	if edited == string(raw) {
		t.Fatal(string(raw))
	}
	if err := os.WriteFile(application.siteFile("notes"), []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}
	// Force mtime newer than registry updated_at.
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(application.siteFile("notes"), future, future); err != nil {
		t.Fatal(err)
	}
	if err := application.ReloadSites(); err != nil {
		t.Fatal(err)
	}
	site, err = application.DB.GetSite("notes")
	if err != nil {
		t.Fatal(err)
	}
	if site.Drill.Schedule.Cron != "30 5 * * *" {
		t.Fatalf("cron %#v", site.Drill)
	}
	if site.Drill.Schedule.LastSlot != "2026-03-15T05:00" {
		t.Fatalf("last_slot wiped: %#v", site.Drill)
	}
}

func TestTestRestoreWritesDrillReportAndWebhook(t *testing.T) {
	application := openTest(t)
	registerNotesSite(t, application, "hello")

	var gotBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("content-type %s", r.Header.Get("Content-Type"))
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		gotBody = body
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	enabled := true
	webhook := server.URL
	if _, err := application.SetDrill("notes", "0 5 * * *", &enabled, &webhook); err != nil {
		t.Fatal(err)
	}
	if _, err := application.CreateBackup("notes"); err != nil {
		t.Fatal(err)
	}
	result, err := application.TestRestore("notes", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if result.DrillReport == "" {
		t.Fatal("missing drill_report path")
	}
	report := readLatestDrill(t, application, "notes")
	if report.Schema != drillSchema || report.Outcome != "pass" || !report.OK {
		t.Fatalf("%#v", report)
	}
	if report.ResticAttestation.SnapshotID == "" || report.ResticAttestation.ScratchPath == "" {
		t.Fatalf("attestation %#v", report.ResticAttestation)
	}
	if report.Webhook == nil || !report.Webhook.Delivered || report.Webhook.StatusCode != http.StatusNoContent {
		t.Fatalf("webhook %#v", report.Webhook)
	}
	if report.Scratch == "" || report.ReportPath == "" || report.ResticAttestation.ScratchPath == "" {
		t.Fatalf("on-disk report should keep local paths: %#v", report)
	}
	var egress DrillReport
	if err := json.Unmarshal(gotBody, &egress); err != nil {
		t.Fatal(err)
	}
	if egress.Schema != drillSchema || egress.Outcome != "pass" || egress.ResticAttestation.SnapshotID == "" {
		t.Fatalf("egress %#v", egress)
	}
	if egress.Scratch != "" || egress.ReportPath != "" || egress.ResticAttestation.ScratchPath != "" || egress.Webhook != nil {
		t.Fatalf("egress leaked local fields: %#v", egress)
	}
	if strings.Contains(string(gotBody), report.Scratch) || strings.Contains(string(gotBody), report.ReportPath) {
		t.Fatalf("webhook body leaked path: %s", gotBody)
	}
	inspected, err := application.Inspect("notes")
	if err != nil {
		t.Fatal(err)
	}
	if inspected.LatestDrill == nil || inspected.LatestDrill.Outcome != "pass" {
		t.Fatalf("%#v", inspected.LatestDrill)
	}
}

func TestFailedTestRestoreWritesFailDrillReport(t *testing.T) {
	application := openTest(t)
	registerNotesSite(t, application, "hello")

	_, err := application.TestRestore("notes", "", "")
	if err == nil {
		t.Fatal("expected restore without backup to fail")
	}
	report := readLatestDrill(t, application, "notes")
	if report.Schema != drillSchema || report.Outcome != "fail" || report.OK {
		t.Fatalf("%#v", report)
	}
	if report.Error == nil || report.Error.Code == "" || report.Error.Message == "" {
		t.Fatalf("error %#v", report.Error)
	}
	inspected, err := application.Inspect("notes")
	if err != nil {
		t.Fatal(err)
	}
	if inspected.LatestDrill == nil || inspected.LatestDrill.Outcome != "fail" || inspected.LatestDrill.OK {
		t.Fatalf("%#v", inspected.LatestDrill)
	}
}

func TestRestoreBackupDoesNotWriteDrillReport(t *testing.T) {
	application := openTest(t)
	registerNotesSite(t, application, "hello")
	if _, err := application.CreateBackup("notes"); err != nil {
		t.Fatal(err)
	}
	scratch := filepath.Join(application.Home, "manual-scratch")
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		t.Fatal(err)
	}
	result, err := application.RestoreBackup("notes", "", scratch)
	if err != nil {
		t.Fatal(err)
	}
	if result.DrillReport != "" {
		t.Fatalf("restore_backup should not write drill_report: %#v", result)
	}
	if _, err := os.Stat(application.latestDrillPath("notes")); !os.IsNotExist(err) {
		t.Fatalf("unexpected drill report: %v", err)
	}
}

func TestWebhookSoftFailDoesNotFailRestore(t *testing.T) {
	application := openTest(t)
	registerNotesSite(t, application, "hello")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	enabled := true
	webhook := server.URL
	if _, err := application.SetDrill("notes", "0 5 * * *", &enabled, &webhook); err != nil {
		t.Fatal(err)
	}
	if _, err := application.CreateBackup("notes"); err != nil {
		t.Fatal(err)
	}
	result, err := application.TestRestore("notes", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !result.OK {
		t.Fatalf("%#v", result)
	}
	report := readLatestDrill(t, application, "notes")
	if report.Outcome != "pass" || report.Webhook == nil || report.Webhook.Delivered || report.Webhook.Error == "" {
		t.Fatalf("%#v", report.Webhook)
	}
}

func TestWebhookNetworkErrorIsSoftFail(t *testing.T) {
	application := openTest(t)
	registerNotesSite(t, application, "hello")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	webhook := server.URL
	server.Close()

	enabled := true
	if _, err := application.SetDrill("notes", "0 5 * * *", &enabled, &webhook); err != nil {
		t.Fatal(err)
	}
	if _, err := application.CreateBackup("notes"); err != nil {
		t.Fatal(err)
	}
	result, err := application.TestRestore("notes", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !result.OK {
		t.Fatalf("%#v", result)
	}
	report := readLatestDrill(t, application, "notes")
	if report.Webhook == nil || report.Webhook.Delivered || !report.Webhook.Attempted || report.Webhook.Error == "" {
		t.Fatalf("%#v", report.Webhook)
	}
}

func TestReadLatestDrillMissingAndCorrupt(t *testing.T) {
	application := openTest(t)
	if _, ok := application.ReadLatestDrill("missing"); ok {
		t.Fatal("expected missing drill")
	}
	registerNotesSite(t, application, "x")
	if err := os.MkdirAll(application.drillDir("notes"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(application.latestDrillPath("notes"), []byte("{not-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := application.ReadLatestDrill("notes"); ok {
		t.Fatal("expected corrupt drill to be ignored")
	}
}

func TestValidateWebhookURL(t *testing.T) {
	cases := []struct {
		url string
		ok  bool
	}{
		{"", true},
		{"https://example.com/hook", true},
		{"http://127.0.0.1:9/hook", true},
		{"http://10.0.0.5/hook", true},
		{"http://169.254.169.254/latest/meta-data", false},
		{"http://metadata.google.internal/", false},
		{"ftp://example.com/hook", false},
		{"example.com/hook", false},
		{"://bad", false},
	}
	for _, tc := range cases {
		err := validateWebhookURL(tc.url)
		if tc.ok && err != nil {
			t.Fatalf("%q: %v", tc.url, err)
		}
		if !tc.ok && err == nil {
			t.Fatalf("%q accepted", tc.url)
		}
	}
}

func TestWebhookEgressReportRedactsLocalFields(t *testing.T) {
	in := DrillReport{
		Schema:     drillSchema,
		OK:         false,
		Outcome:    "fail",
		Scratch:    "/tmp/scratch",
		ReportPath: "/home/x/var/drills/a.json",
		Error:      &DrillError{Code: "no_snapshot", Message: "No snapshot under /secret/path."},
		ResticAttestation: ResticAttestation{
			SnapshotID:  "abc123",
			ScratchPath: "/tmp/scratch",
		},
		Webhook: &DrillWebhookStatus{Attempted: true},
	}
	out := webhookEgressReport(in)
	if out.Scratch != "" || out.ReportPath != "" || out.ResticAttestation.ScratchPath != "" || out.Webhook != nil {
		t.Fatalf("%#v", out)
	}
	if out.ResticAttestation.SnapshotID != "abc123" || out.Outcome != "fail" {
		t.Fatalf("%#v", out)
	}
	if out.Error == nil || out.Error.Code != "no_snapshot" || out.Error.Message != "Restore drill failed." {
		t.Fatalf("%#v", out.Error)
	}
	if in.Scratch == "" || in.Error.Message == "Restore drill failed." {
		t.Fatal("egress helper must not mutate the on-disk report")
	}
}

func TestValidateDrill(t *testing.T) {
	if err := validateDrill(model.Drill{}); err != nil {
		t.Fatal(err)
	}
	if err := validateDrill(model.Drill{Schedule: model.Schedule{Enabled: true, Cron: "0 5 * * *"}}); err != nil {
		t.Fatal(err)
	}
	if err := validateDrill(model.Drill{Schedule: model.Schedule{Enabled: true, Cron: "bad"}}); err == nil {
		t.Fatal("expected bad cron")
	}
}

func TestRunScheduledDrills(t *testing.T) {
	application := openTest(t)
	registerNotesSite(t, application, "hello")
	if _, err := application.CreateBackup("notes"); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 15, 5, 0, 0, 0, time.Local)
	enabled := true
	if _, err := application.SetDrill("notes", "0 5 * * *", &enabled, nil); err != nil {
		t.Fatal(err)
	}
	first, err := application.RunScheduled(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Drills.Ran) != 1 || !first.Drills.Ran[0].OK {
		t.Fatalf("%#v", first.Drills)
	}
	if _, err := os.Stat(application.latestDrillPath("notes")); err != nil {
		t.Fatal(err)
	}
	second, err := application.RunScheduled(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Drills.Ran) != 0 {
		t.Fatalf("expected already_ran skip, got %#v", second.Drills)
	}
	found := false
	for _, skipped := range second.Drills.Skipped {
		if skipped.ID == "notes" && skipped.Reason == "already_ran" {
			found = true
		}
	}
	if !found {
		t.Fatalf("%#v", second.Drills.Skipped)
	}
}

func TestRunScheduledDrillSkipsDisabledAndNotDue(t *testing.T) {
	application := openTest(t)
	registerNotesSite(t, application, "hello")
	if _, err := application.CreateBackup("notes"); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 15, 5, 0, 0, 0, time.Local)

	out, err := application.RunScheduled(now)
	if err != nil {
		t.Fatal(err)
	}
	if !drillSkipped(out.Drills, "notes", "disabled") {
		t.Fatalf("%#v", out.Drills.Skipped)
	}

	enabled := true
	if _, err := application.SetDrill("notes", "0 6 * * *", &enabled, nil); err != nil {
		t.Fatal(err)
	}
	out, err = application.RunScheduled(now)
	if err != nil {
		t.Fatal(err)
	}
	if !drillSkipped(out.Drills, "notes", "not_due") {
		t.Fatalf("%#v", out.Drills.Skipped)
	}
}

func TestRunScheduledDrillRecordsFailureWithoutBackup(t *testing.T) {
	application := openTest(t)
	registerNotesSite(t, application, "hello")
	now := time.Date(2026, 3, 15, 5, 0, 0, 0, time.Local)
	enabled := true
	if _, err := application.SetDrill("notes", "0 5 * * *", &enabled, nil); err != nil {
		t.Fatal(err)
	}
	out, err := application.RunScheduled(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Drills.Ran) != 1 || out.Drills.Ran[0].OK || out.Drills.Ran[0].Error == "" {
		t.Fatalf("%#v", out.Drills.Ran)
	}
	report := readLatestDrill(t, application, "notes")
	if report.Outcome != "fail" {
		t.Fatalf("%#v", report)
	}
}

func TestTimeFromSlot(t *testing.T) {
	parsed := timeFromSlot("2026-03-15T05:00")
	if parsed.Year() != 2026 || parsed.Month() != 3 || parsed.Day() != 15 || parsed.Hour() != 5 {
		t.Fatalf("%v", parsed)
	}
	fallback := timeFromSlot("not-a-slot")
	if fallback.IsZero() {
		t.Fatal("expected fallback now")
	}
}

func drillSkipped(drills ScheduledDrills, id, reason string) bool {
	for _, skipped := range drills.Skipped {
		if skipped.ID == id && skipped.Reason == reason {
			return true
		}
	}
	return false
}
