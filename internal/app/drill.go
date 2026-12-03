package app

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"backupbinder/internal/fail"
	"backupbinder/internal/model"
	"backupbinder/internal/schedule"
)

const drillSchema = "backupbinder.drill/v1"

// DrillReport is the durable restore-drill receipt written under var/drills.
type DrillReport struct {
	Schema             string              `json:"schema"`
	OK                 bool                `json:"ok"`
	SiteID             string              `json:"site_id"`
	RunID              string              `json:"run_id,omitempty"`
	StartedAt          string              `json:"started_at"`
	FinishedAt         string              `json:"finished_at"`
	Outcome            string              `json:"outcome"`
	Error              *DrillError         `json:"error,omitempty"`
	Scratch            string              `json:"scratch,omitempty"`
	FilesMatch         bool                `json:"files_match"`
	FileCount          int                 `json:"file_count,omitempty"`
	DatabaseImportable bool                `json:"database_importable"`
	LiveSiteUntouched  bool                `json:"live_site_untouched"`
	RestoreConfidence  string              `json:"restore_confidence,omitempty"`
	ResticAttestation  ResticAttestation   `json:"restic_attestation"`
	Webhook            *DrillWebhookStatus `json:"webhook,omitempty"`
	ReportPath         string              `json:"report_path,omitempty"`
}

type DrillError struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
}

type ResticAttestation struct {
	SnapshotID  string `json:"snapshot_id,omitempty"`
	ScratchPath string `json:"scratch_path,omitempty"`
}

type DrillWebhookStatus struct {
	Attempted  bool   `json:"attempted"`
	Delivered  bool   `json:"delivered"`
	StatusCode int    `json:"status_code,omitempty"`
	Error      string `json:"error,omitempty"`
}

// LatestDrill is the inspect_site summary of the last drill report.
type LatestDrill struct {
	Outcome           string `json:"outcome"`
	FinishedAt        string `json:"finished_at"`
	RunID             string `json:"run_id,omitempty"`
	RestoreConfidence string `json:"restore_confidence,omitempty"`
	ReportPath        string `json:"report_path"`
	OK                bool   `json:"ok"`
}

func validateDrill(drill model.Drill) error {
	if drill.Schedule.Enabled || drill.Schedule.Cron != "" {
		if err := schedule.Check(drill.Schedule.Cron); err != nil {
			return err
		}
	}
	if err := validateWebhookURL(drill.WebhookURL); err != nil {
		return err
	}
	return nil
}

func validateWebhookURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fail.New("bad_webhook", "A drill webhook must be an http or https URL.")
	}
	if webhookHostForbidden(parsed.Hostname()) {
		return fail.New("bad_webhook", "A drill webhook cannot target link-local or cloud-metadata addresses.")
	}
	return nil
}

// webhookHostForbidden blocks obvious SSRF targets while allowing loopback and
// RFC1918 — local-first operators often point drills at an on-box receiver.
func webhookHostForbidden(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	switch host {
	case "metadata", "metadata.google.internal":
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}

// webhookEgressReport returns a copy safe to POST off-box: keep outcome and
// snapshot attestation, drop local paths and on-disk report location.
func webhookEgressReport(report DrillReport) DrillReport {
	out := report
	out.Scratch = ""
	out.ReportPath = ""
	out.Webhook = nil
	out.ResticAttestation.ScratchPath = ""
	if out.Error != nil {
		code := out.Error.Code
		out.Error = &DrillError{Code: code, Message: "Restore drill failed."}
	}
	return out
}

// SetDrill updates the restore-drill schedule and optional webhook URL.
// Omit cron or enabled to leave that saved value unchanged. Pass webhookURL
// to set or clear the webhook (nil leaves it unchanged; empty string clears).
func (a *App) SetDrill(siteID, cron string, enabled *bool, webhookURL *string) (model.Drill, error) {
	site, err := a.DB.GetSite(siteID)
	if err != nil {
		return model.Drill{}, err
	}
	cron = strings.TrimSpace(cron)
	if enabled == nil && cron == "" && webhookURL == nil {
		return model.Drill{}, fail.New("bad_command", "Pass --cron, --enabled, or --webhook-url. Omit a flag to leave that saved value unchanged.")
	}
	next := site.Drill
	if cron != "" {
		next.Schedule.Cron = cron
	}
	if enabled != nil {
		next.Schedule.Enabled = *enabled
	}
	if webhookURL != nil {
		next.WebhookURL = strings.TrimSpace(*webhookURL)
	}
	if err := validateDrill(next); err != nil {
		return model.Drill{}, err
	}
	if err := a.DB.SaveDrill(site.ID, next); err != nil {
		return model.Drill{}, err
	}
	if err := a.saveSiteFile(site.ID); err != nil {
		return model.Drill{}, err
	}
	return next, nil
}

func (a *App) drillDir(siteID string) string {
	return filepath.Join(a.Home, "drills", siteID)
}

func (a *App) latestDrillPath(siteID string) string {
	return filepath.Join(a.drillDir(siteID), "latest.json")
}

// ReadLatestDrill returns the last restore-drill report summary, if any.
func (a *App) ReadLatestDrill(siteID string) (LatestDrill, bool) {
	raw, err := os.ReadFile(a.latestDrillPath(siteID))
	if err != nil {
		return LatestDrill{}, false
	}
	var report DrillReport
	if json.Unmarshal(raw, &report) != nil {
		return LatestDrill{}, false
	}
	path := report.ReportPath
	if path == "" {
		path = a.latestDrillPath(siteID)
	}
	return LatestDrill{
		Outcome: report.Outcome, FinishedAt: report.FinishedAt, RunID: report.RunID,
		RestoreConfidence: report.RestoreConfidence, ReportPath: path, OK: report.OK,
	}, true
}

func (a *App) finishDrill(siteID string, started time.Time, snapshotID string, result RestoreResult, restoreErr error) string {
	site, err := a.DB.GetSite(siteID)
	if err != nil {
		return ""
	}
	finished := time.Now().UTC()
	report := DrillReport{
		Schema:             drillSchema,
		OK:                 restoreErr == nil && result.OK,
		SiteID:             siteID,
		RunID:              result.RunID,
		StartedAt:          started.UTC().Format(time.RFC3339Nano),
		FinishedAt:         finished.Format(time.RFC3339Nano),
		Scratch:            result.Scratch,
		FilesMatch:         result.FilesMatch,
		FileCount:          result.FileCount,
		DatabaseImportable: result.DatabaseImportable,
		LiveSiteUntouched:  result.LiveSiteUntouched,
		RestoreConfidence:  result.RestoreConfidence,
		ResticAttestation: ResticAttestation{
			SnapshotID:  snapshotID,
			ScratchPath: result.Scratch,
		},
	}
	if report.OK {
		report.Outcome = "pass"
	} else {
		report.Outcome = "fail"
		report.Error = &DrillError{Message: "Restore drill failed."}
		if restoreErr != nil {
			report.Error.Message = restoreErr.Error()
			if fe, ok := restoreErr.(*fail.Error); ok {
				report.Error.Code = fe.Code
				report.Error.Message = fe.Message
			}
		}
	}
	dir := a.drillDir(siteID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return ""
	}
	stamp := finished.Format("20060102T150405.000000000")
	name := stamp
	if report.RunID != "" {
		name = stamp + "-" + report.RunID
	}
	path := filepath.Join(dir, name+".json")
	report.ReportPath = path
	if site.Drill.WebhookURL != "" {
		report.Webhook = postDrillWebhook(site.Drill.WebhookURL, webhookEgressReport(report))
	}
	if err := writePrivateJSON(path, report); err != nil {
		return ""
	}
	if err := writePrivateJSON(a.latestDrillPath(siteID), report); err != nil {
		return ""
	}
	return path
}

func postDrillWebhook(rawURL string, report DrillReport) *DrillWebhookStatus {
	status := &DrillWebhookStatus{Attempted: true}
	body, err := json.Marshal(report)
	if err != nil {
		status.Error = "Could not encode the drill report."
		return status
	}
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodPost, rawURL, bytes.NewReader(body))
	if err != nil {
		status.Error = "Could not build the webhook request."
		return status
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		status.Error = "Webhook delivery failed."
		return status
	}
	defer resp.Body.Close()
	status.StatusCode = resp.StatusCode
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		status.Error = "Webhook returned a non-success status."
		return status
	}
	status.Delivered = true
	return status
}
