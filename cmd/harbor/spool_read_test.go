package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SummerXaa-Z/agent-harbor/internal/wrap"
)

func marshalSpoolLine(t *testing.T, event wrap.Event) string {
	t.Helper()
	b, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	return string(b) + "\n"
}

func TestLocalSpoolAuditWhyReviewRoundTrip(t *testing.T) {
	spool := t.TempDir()
	now := time.Now().UTC().Truncate(time.Second)

	oldEvent := wrap.Event{
		ID: "trc_old", CallerID: "claude-code", TargetID: "node_repl",
		Capability: "js", Method: "tools/call", Decision: "allowed",
		Outcome: "ok", Reason: "wrap passthrough", Source: "wrap",
		CreatedAt: now.AddDate(0, 0, -14),
	}
	allowedHighRisk := wrap.Event{
		ID: "trc_allow_hr", CallerID: "claude-code", TargetID: "node_repl",
		Capability: "delete_temp", Method: "tools/call", Decision: "allowed",
		Outcome: "ok", Reason: "wrap passthrough", Source: "wrap",
		RiskFlags:  []string{"delete"},
		ArgsDigest: "sha256:" + strings.Repeat("a", 64),
		CreatedAt:  now.Add(-2 * time.Hour),
	}
	// Legacy denied record with empty outcome must normalize to "denied".
	legacyDenied := wrap.Event{
		ID: "trc_deny_legacy", CallerID: "claude-code", TargetID: "node_repl",
		Capability: "export_all", Method: "tools/call", Decision: "denied",
		Outcome: "", Reason: "exports blocked", RuleRef: "harbor.yaml:12",
		Source: "wrap", RiskFlags: []string{"export"},
		ArgsDigest: "sha256:" + strings.Repeat("b", 64),
		CreatedAt:  now.Add(-1 * time.Hour),
	}
	recentBenign := wrap.Event{
		ID: "trc_recent_ok", CallerID: "claude-code", TargetID: "node_repl",
		Capability: "js", Method: "tools/call", Decision: "allowed",
		Outcome: "ok", Reason: "wrap passthrough", Source: "wrap",
		CreatedAt: now.Add(-10 * time.Minute),
	}

	// Spread out-of-order across two files, plus an identical duplicate.
	if err := os.WriteFile(filepath.Join(spool, "wrap-b.jsonl"),
		[]byte(marshalSpoolLine(t, recentBenign)+marshalSpoolLine(t, legacyDenied)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(spool, "wrap-a.jsonl"),
		[]byte(marshalSpoolLine(t, allowedHighRisk)+marshalSpoolLine(t, oldEvent)+marshalSpoolLine(t, legacyDenied)), 0o600); err != nil {
		t.Fatal(err)
	}

	// audit: ascending order, deduped, newest-N limit, and high-risk filter.
	var out, errOut strings.Builder
	if code := run([]string{"audit", "--spool", spool, "--limit", "2", "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("audit --spool exit = %d stderr = %s", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 newest lines, got %d: %s", len(lines), out.String())
	}
	var first, second traceRow
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(lines[1]), &second); err != nil {
		t.Fatal(err)
	}
	if first.ID != "trc_deny_legacy" || first.Outcome != "denied" || first.ToolName != "export_all" {
		t.Fatalf("unexpected first newest row: %+v", first)
	}
	if second.ID != "trc_recent_ok" || second.ToolName != "js" {
		t.Fatalf("unexpected second newest row: %+v", second)
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"audit", "--spool", spool, "--high-risk", "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("audit --high-risk exit = %d stderr = %s", code, errOut.String())
	}
	hrLines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(hrLines) != 2 || !strings.Contains(hrLines[0], "trc_allow_hr") || !strings.Contains(hrLines[1], "trc_deny_legacy") {
		t.Fatalf("high-risk filter mismatch: %s", out.String())
	}

	// why: text and --json, plus missing trace exits 2.
	out.Reset()
	errOut.Reset()
	if code := run([]string{"why", "--spool", spool, "trc_deny_legacy"}, &out, &errOut); code != 0 {
		t.Fatalf("why exit = %d stderr = %s", code, errOut.String())
	}
	for _, want := range []string{"trc_deny_legacy", "DENIED", "source   wrap", "tool     export_all", "outcome  denied", "exports blocked", "harbor.yaml:12"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("why output missing %q:\n%s", want, out.String())
		}
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"why", "--spool", spool, "--json", "trc_deny_legacy"}, &out, &errOut); code != 0 {
		t.Fatalf("why --json exit = %d stderr = %s", code, errOut.String())
	}
	var whyRow traceRow
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &whyRow); err != nil || whyRow.ID != "trc_deny_legacy" || whyRow.Outcome != "denied" {
		t.Fatalf("why --json mismatch: err=%v row=%+v", err, whyRow)
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"why", "--spool", spool, "trc_missing"}, &out, &errOut); code != 2 {
		t.Fatalf("why missing trace exit = %d, want 2", code)
	}

	// review: 7-day window drops trc_old, uses target.tool names, suggests only unblocked high-risk.
	out.Reset()
	errOut.Reset()
	if code := run([]string{"review", "--spool", spool, "--days", "7"}, &out, &errOut); code != 0 {
		t.Fatalf("review exit = %d stderr = %s", code, errOut.String())
	}
	reviewText := out.String()
	for _, want := range []string{"last 7 day(s): 3 call(s), 1 denied", "node_repl.delete_temp", "node_repl.export_all", "node_repl.js", `"node_repl.delete_temp"`} {
		if !strings.Contains(reviewText, want) {
			t.Fatalf("review output missing %q:\n%s", want, reviewText)
		}
	}
	if strings.Contains(reviewText, `"node_repl.export_all"`) {
		t.Fatalf("already-denied capability should not be suggested:\n%s", reviewText)
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"review", "--spool", spool, "--days", "7", "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("review --json exit = %d stderr = %s", code, errOut.String())
	}
	var report reviewJSONReport
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &report); err != nil {
		t.Fatalf("decode review json: %v", err)
	}
	if report.TotalCalls != 3 || report.DeniedCalls != 1 || len(report.Suggestions) != 1 {
		t.Fatalf("unexpected review report: %+v", report)
	}

	// --local reads $HOME/.harbor/spool even when HARBOR_URL points at a dead server.
	fakeHome := t.TempDir()
	homeSpool := filepath.Join(fakeHome, ".harbor", "spool")
	if err := os.MkdirAll(homeSpool, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(homeSpool, "wrap-home.jsonl"), []byte(marshalSpoolLine(t, recentBenign)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", fakeHome)
	t.Setenv("HARBOR_URL", "http://127.0.0.1:1")
	out.Reset()
	errOut.Reset()
	if code := run([]string{"audit", "--local"}, &out, &errOut); code != 0 {
		t.Fatalf("audit --local should ignore HARBOR_URL env, exit=%d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "node_repl") || !strings.Contains(out.String(), "js") {
		t.Fatalf("audit --local missing expected event: %s", out.String())
	}

	// Missing spool directory is treated as empty for audit/review, not found for why.
	missingDir := filepath.Join(t.TempDir(), "does-not-exist")
	out.Reset()
	errOut.Reset()
	if code := run([]string{"audit", "--spool", missingDir}, &out, &errOut); code != 0 || out.String() != "" {
		t.Fatalf("missing spool audit: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if code := run([]string{"review", "--spool", missingDir}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "0 call(s), 0 denied") {
		t.Fatalf("missing spool review: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}

func TestLocalSpoolEndToEndFromWrapPump(t *testing.T) {
	dir := t.TempDir()
	policyPath := filepath.Join(dir, "harbor.yaml")
	spoolDir := filepath.Join(dir, "spool")
	policyYAML := `version: 1
workspaces:
  - id: main
    strict: false
    targets:
      - id: node_repl
agents:
  - id: claude-code
    workspace: main
    deny:
      - capability: "node_repl.export_all"
        reason: exports stay manual
`
	if err := os.WriteFile(policyPath, []byte(policyYAML), 0o600); err != nil {
		t.Fatal(err)
	}

	clientInR, clientInW := io.Pipe()
	clientOutR, clientOutW := io.Pipe()
	childInR, childInW := io.Pipe()
	childOutR, childOutW := io.Pipe()

	// Minimal in-process stdio responder for allowed calls.
	go func() {
		defer childOutW.Close()
		scanner := bufio.NewScanner(childInR)
		for scanner.Scan() {
			var req map[string]any
			if json.Unmarshal(scanner.Bytes(), &req) != nil {
				continue
			}
			encodedID, _ := json.Marshal(req["id"])
			_, _ = io.WriteString(childOutW, `{"jsonrpc":"2.0","id":`+string(encodedID)+`,"result":{"content":[{"type":"text","text":"ok"}]}}`+"\n")
		}
	}()

	pump := wrap.NewPump(wrap.Options{
		AgentID:    "claude-code",
		TargetID:   "node_repl",
		PolicyPath: policyPath,
		SpoolDir:   spoolDir,
	})
	pumpDone := make(chan error, 1)
	go func() {
		pumpDone <- pump.Run(clientInR, clientOutW, childInW, childOutR)
		_ = childInW.Close()
		_ = clientOutW.Close()
	}()

	reader := bufio.NewReader(clientOutR)
	_, _ = io.WriteString(clientInW, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"delete_temp","arguments":{"file":"a"}}}`+"\n")
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(clientInW, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"export_all","arguments":{}}}`+"\n")
	denyLine, err := reader.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	_ = clientInW.Close()
	<-pumpDone

	var denyResp struct {
		Error struct {
			Data struct {
				AuditID string `json:"auditId"`
			} `json:"data"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(denyLine), &denyResp); err != nil || denyResp.Error.Data.AuditID == "" {
		t.Fatalf("unexpected deny response: %s", denyLine)
	}

	var out, errOut strings.Builder
	if code := run([]string{"audit", "--spool", spoolDir}, &out, &errOut); code != 0 {
		t.Fatalf("audit exit=%d err=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "delete_temp") || !strings.Contains(out.String(), "export_all") || !strings.Contains(out.String(), "denied") {
		t.Fatalf("audit output unexpected:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"why", "--spool", spoolDir, denyResp.Error.Data.AuditID}, &out, &errOut); code != 0 {
		t.Fatalf("why exit=%d err=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "exports stay manual") || !strings.Contains(out.String(), "outcome  denied") {
		t.Fatalf("why output unexpected:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"review", "--spool", spoolDir, "--days", "7"}, &out, &errOut); code != 0 {
		t.Fatalf("review exit=%d err=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"node_repl.delete_temp"`) {
		t.Fatalf("review should suggest unblocked delete_temp:\n%s", out.String())
	}
}

func TestLocalSpoolValidationAndSafetyBoundaries(t *testing.T) {
	spool := t.TempDir()
	now := time.Now().UTC().Truncate(time.Second)
	validLine := marshalSpoolLine(t, wrap.Event{
		ID: "trc_ok", CallerID: "claude-code", TargetID: "node_repl",
		Capability: "js", Method: "tools/call", Decision: "allowed",
		Outcome: "ok", Source: "wrap", CreatedAt: now,
	})

	// Conflicting flags must fail closed with exit 2.
	for _, cmd := range [][]string{
		{"audit", "--local", "--url", "http://127.0.0.1:9090"},
		{"audit", "--spool", spool, "--admin-key", "k"},
		{"audit", "--spool", ""},
		{"audit", "--limit", "0", "--local"},
		{"why", "--local", "--url", "http://127.0.0.1:9090", "trc_ok"},
		{"review", "--spool", spool, "--admin-key", "k"},
		{"review", "--local", "--days", "0"},
	} {
		var out, errOut strings.Builder
		if code := run(cmd, &out, &errOut); code != 2 {
			t.Fatalf("cmd %v exit = %d, want 2 (stderr=%s)", cmd, code, errOut.String())
		}
	}

	// Degraded marker warns on stderr while keeping --json stdout valid;
	// incomplete final line is deferred rather than failing.
	if err := os.WriteFile(filepath.Join(spool, wrap.SpoolWriteFailureMarker), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(spool, "wrap-1.jsonl"), []byte(validLine+`{"id":"partial"`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut strings.Builder
	if code := run([]string{"audit", "--spool", spool, "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("degraded + partial spool should still return complete rows: code=%d err=%s", code, errOut.String())
	}
	var decoded traceRow
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &decoded); err != nil || decoded.ID != "trc_ok" {
		t.Fatalf("stdout must stay valid JSON: out=%q err=%v", out.String(), err)
	}
	if !strings.Contains(errOut.String(), "degraded") || !strings.Contains(errOut.String(), "incomplete") {
		t.Fatalf("expected degraded and incomplete notices on stderr: %q", errOut.String())
	}

	// Conflicting duplicate trace ID must fail closed with exit 2.
	conflictDir := t.TempDir()
	conflictLine := marshalSpoolLine(t, wrap.Event{
		ID: "trc_ok", CallerID: "claude-code", TargetID: "node_repl",
		Capability: "js_reset", Method: "tools/call", Decision: "denied",
		Outcome: "denied", Source: "wrap", CreatedAt: now,
	})
	if err := os.WriteFile(filepath.Join(conflictDir, "wrap-1.jsonl"), []byte(validLine), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(conflictDir, "wrap-2.jsonl"), []byte(conflictLine), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"audit", "--spool", conflictDir}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "conflicting duplicate") {
		t.Fatalf("conflicting duplicate should fail with exit 2: code=%d err=%s", code, errOut.String())
	}

	// Symlink spool entry must be rejected with exit 2.
	linkDir := t.TempDir()
	target := filepath.Join(t.TempDir(), "elsewhere.jsonl")
	if err := os.WriteFile(target, []byte(validLine), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(linkDir, "wrap-link.jsonl")); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"audit", "--spool", linkDir}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "not a regular file") {
		t.Fatalf("symlink spool should fail with exit 2: code=%d err=%s", code, errOut.String())
	}

	// Malformed JSON complete line must fail with exit 2.
	badDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(badDir, "wrap-bad.jsonl"), []byte(`{"id":"x","source":"wrap","unknownField":1}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"review", "--spool", badDir}, &out, &errOut); code != 2 {
		t.Fatalf("malformed spool line should fail with exit 2: code=%d err=%s", code, errOut.String())
	}
}
