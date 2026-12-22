package httpapi_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SummerXaa-Z/agent-harbor/internal/domain"
	"github.com/SummerXaa-Z/agent-harbor/internal/httpapi"
	"github.com/SummerXaa-Z/agent-harbor/internal/security"
	"github.com/SummerXaa-Z/agent-harbor/internal/store"
)

// Exercise the same router and assertions in Go-only CI and with the local MCP SDK.
// Count requests at the upstream boundary independently of the gateway's traces.
func TestPermissionPackageApprovalLoop(t *testing.T) {
	upstream, source := approvalLoopUpstream(t)
	var requests atomic.Int32
	mcp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-Admin-Key") != "" {
			t.Error("gateway credentials reached the upstream")
			http.Error(w, "unexpected credentials", http.StatusBadRequest)
			return
		}
		upstream.ServeHTTP(w, r)
	}))
	defer mcp.Close()

	requester, _ := security.NewAdminKey()
	reviewer, _ := security.NewAdminKey()
	westAdmin, _ := security.NewAdminKey()
	router := httpapi.New(store.NewMemory(), httpapi.WithPrivateUpstreamsAllowed(true),
		httpapi.WithAdminIdentities([]httpapi.AdminIdentity{
			{Actor: "requester", Key: requester},
			{Actor: "reviewer", Key: reviewer, Role: "security_reviewer"},
			{Actor: "west-admin", Key: westAdmin, Role: "tenant_admin", TenantID: "west"},
		})).Router()
	admin := func(method, path string, body any, want int) *httptest.ResponseRecorder {
		t.Helper()
		res := requestWithAdmin(t, router, method, "/api/v1/"+path, body, "", requester)
		if res.Code != want {
			t.Fatalf("%s %s: HTTP %d, want %d", method, path, res.Code, want)
		}
		return res
	}
	reject := func(path string, body any, status int, code, message string) {
		t.Helper()
		res := admin("POST", path, body, status)
		var failure apiEnvelope
		if json.Unmarshal(res.Body.Bytes(), &failure) != nil || failure.Error != code || !strings.Contains(failure.Message, message) {
			t.Fatalf("%s: expected %s (%s), got %s", path, code, message, failure.Error)
		}
	}

	const workspace = "ws-support"
	const subject = "user:support-001"
	admin("POST", "tenants", map[string]string{"id": "root", "name": "Platform"}, 201)
	for _, tenant := range []string{"east", "west"} {
		admin("POST", "tenants", map[string]string{"id": tenant, "name": tenant, "parentTenantId": "root"}, 201)
	}
	target := decodeData[agentResponse](t, admin("POST", "agents", map[string]any{
		"tenantId": "root", "workspaceId": workspace, "name": "Support MCP", "channelType": "mcp", "status": "active",
		"channelConfig": map[string]string{"endpoint": mcp.URL + "/mcp"},
	}, 201))
	rpcPath := "/api/v1/mcp/agents/" + target.ID + "/rpc"
	newCaller := func(tenant string) keyResponse {
		t.Helper()
		agent := decodeData[agentResponse](t, admin("POST", "agents", map[string]string{
			"tenantId": tenant, "workspaceId": workspace, "name": "Support", "channelType": "local", "status": "active",
		}, 201))
		return decodeData[keyResponse](t, admin("POST", "agent-keys", map[string]any{
			"agentId": agent.ID, "name": "temporary", "expiresInSeconds": 300,
		}, 201))
	}
	east, west := newCaller("east"), newCaller("west")
	tools := decodeData[[]capabilityResponse](t, admin("POST", "targets/"+target.ID+"/capabilities:refresh", nil, 200))
	update := capabilityByKey(t, tools, "update_ticket")
	export := capabilityByKey(t, tools, "export_contracts")
	admin("PATCH", "capabilities/"+update.ID, map[string]any{"dataDomains": []string{"support"}}, 200)

	call := func(run, tenant string, key keyResponse, tool capabilityResponse, reason string) domain.TraceEvent {
		t.Helper()
		args := map[string]string{"ticketId": "T-1000", "status": "triaged"}
		if tool.Key == "export_contracts" {
			args = map[string]string{"format": "json"}
		}
		body := map[string]any{"jsonrpc": "2.0", "id": run, "method": "tools/call",
			"params": map[string]any{"name": tool.Key, "arguments": args}}
		before := requests.Load()
		res := requestWithRunIDAndSubject(t, router, "POST", rpcPath, body, key.Key, run, subject)
		hits := int(requests.Load() - before)
		traces := decodeData[[]domain.TraceEvent](t, admin("GET", "audit/traces?runId="+run, nil, 200))
		if len(traces) != 1 {
			t.Fatalf("%s: expected one runtime trace, got %d", run, len(traces))
		}
		tr := traces[0]
		if tr.ID == "" || tr.RunID != run || tr.TenantID != tenant || tr.WorkspaceID != workspace ||
			tr.CallerID != key.AgentID || tr.CallerInstanceID != key.AgentID || tr.SubjectID != subject ||
			tr.TargetID != target.ID || tr.CapabilityID != tool.ID || tr.RouteType != "mcp" || tr.RouteKey != "tools/call" {
			t.Fatalf("%s: trace identity or route mismatch", run)
		}
		if reason != "" {
			var denied apiEnvelope
			if json.Unmarshal(res.Body.Bytes(), &denied) != nil || res.Code != 403 || denied.Code != 403 ||
				denied.Error != "PERMISSION_DENIED" || denied.Message != reason || tr.Reason != reason ||
				tr.Decision != domain.TraceDecisionDenied || hits != 0 || tr.UpstreamAttempts != 0 || tr.UpstreamStatus != 0 {
				t.Fatalf("%s: expected local denial %q, got HTTP %d, decision=%s reason=%q hits=%d", run, reason, res.Code, tr.Decision, tr.Reason, hits)
			}
		} else {
			rpc := decodeMCPResult(t, res)
			if rpc.ID != run || rpc.Result.IsError || len(rpc.Result.Content) != 1 || rpc.Result.Content[0].Type != "text" ||
				tr.Decision != domain.TraceDecisionAllowed || hits != 1 || tr.UpstreamAttempts != 1 || tr.UpstreamStatus != 200 || tr.UpstreamError != "" {
				t.Fatalf("%s: expected one successful tools/call, decision=%s hits=%d", run, tr.Decision, hits)
			}
			var result struct {
				Source, TicketID, Status string
				Updated                  bool
			}
			if json.Unmarshal([]byte(rpc.Result.Content[0].Text), &result) != nil || result.Source != source ||
				!result.Updated || result.TicketID != args["ticketId"] || result.Status != args["status"] {
				t.Fatalf("%s: missing %s ticket update receipt", run, source)
			}
			t.Logf("receipt source=%s ticket=%s status=%s updated=true", result.Source, result.TicketID, result.Status)
		}
		t.Logf("run=%s tenant=%s tool=%s HTTP=%d decision=%s upstream=%d trace=%s reason=%q", run, tenant, tool.Key, res.Code, tr.Decision, hits, tr.ID, tr.Reason)
		return tr
	}

	const approvals = "permission-packages/approval-requests"
	const apply = "permission-packages:apply"
	input := domain.PermissionPackageDraftRequest{
		TenantID: "east", WorkspaceID: workspace, CallerInstanceID: east.AgentID, TargetID: target.ID,
		SubjectSelector: "user:support-*", TemplateID: "support-ticket-triage", RequestedCapabilityID: update.ID,
		Region: "us-east", RequestText: "Triage support tickets.",
	}
	pending := decodeData[permissionPackageApprovalRequestResponse](t, admin("POST", approvals, input, 201))
	if pending.Status != "pending" || pending.RequestedBy != "requester" || pending.PolicyGate.Decision != "approval_required" {
		t.Fatal("expected pending, approval-required request")
	}
	change := domain.PermissionPackageApplyRequest{PermissionPackageDraftRequest: input, ApprovalRequestID: pending.ID}
	reject(apply, change, 400, "VALIDATION_FAILED", "must be approved before apply")
	call("pending", "east", east, update, "capability is not approved")
	approve := approvals + "/" + pending.ID + "/approve"
	reject(approve, nil, 403, "PERMISSION_DENIED", "cannot resolve their own")
	review := requestWithAdmin(t, router, "POST", "/api/v1/"+approve, nil, "", reviewer)
	if review.Code != http.StatusOK {
		t.Fatalf("approval: HTTP %d, want 200", review.Code)
	}
	approved := decodeData[permissionPackageApprovalRequestResponse](t, review)
	if approved.ID != pending.ID || approved.Status != "approved" || approved.ReviewedBy != "reviewer" {
		t.Fatal("expected a separate reviewer's approval")
	}
	call("before-apply", "east", east, update, "capability is not approved")
	app := decodeData[permissionPackageApplyResponse](t, admin("POST", apply, change, 201)).Application
	if app == nil || app.ID == "" || !slices.Equal(app.AllowedCapabilityIDs, []string{update.ID}) || len(app.InstanceAssignmentIDs) != 1 {
		t.Fatal("expected a single applied update_ticket assignment")
	}
	reject(apply, change, 400, "PERMISSION_PACKAGE_APPROVAL_ALREADY_CONSUMED", "already consumed")
	t.Logf("requester -> reviewer -> applied once: approval=%s application=%s", pending.ID, app.ID)
	allowed := call("granted", "east", east, update, "")
	if allowed.InstanceAssignmentID != app.InstanceAssignmentIDs[0] || !slices.Contains(app.TenantEntitlementIDs, allowed.EntitlementID) ||
		!slices.Contains(app.WorkspaceAssignmentIDs, allowed.WorkspaceAssignmentID) {
		t.Fatal("runtime trace does not reference the applied grant chain")
	}
	call("unassigned", "east", east, export, "capability is not approved")
	call("other-tenant", "west", west, update, "tenant has no entitlement for capability")

	// A sibling administrator can inspect their own denial but cannot inspect or revoke the grant.
	westRequest := func(method, path string) *httptest.ResponseRecorder {
		t.Helper()
		return requestWithAdmin(t, router, method, "/api/v1/"+path, nil, "", westAdmin)
	}
	visible := decodeData[[]domain.TraceEvent](t, westRequest("GET", "audit/traces"))
	events := decodeData[[]auditEventResponse](t, westRequest("GET", "audit/events?resourceId="+app.ID))
	if len(visible) != 1 || visible[0].RunID != "other-tenant" || len(events) != 0 {
		t.Fatal("west admin should see only west's denial and no east application events")
	}
	assignmentPath := "instance-assignments/" + allowed.InstanceAssignmentID
	if res := westRequest("DELETE", assignmentPath); res.Code != 403 {
		t.Fatalf("cross-tenant revocation: HTTP %d, want 403", res.Code)
	}
	t.Log("west admin: audit scoped to west, cross-tenant revocation denied")

	checkCatalog := func(run string, want ...string) {
		t.Helper()
		body := map[string]string{"jsonrpc": "2.0", "id": run, "method": "tools/list"}
		res := requestWithRunIDAndSubject(t, router, "POST", rpcPath, body, east.Key, run, subject)
		rpc := decodeMCPResult(t, res)
		if rpc.ID != run || rpc.Result.IsError || rpc.Result.Tools == nil || len(rpc.Result.Tools) != len(want) {
			t.Fatalf("%s: expected visible tools %v", run, want)
		}
		for _, name := range want {
			if !mcpToolNamesContain(rpc.Result.Tools, name) {
				t.Fatalf("%s: missing %s", run, name)
			}
		}
		t.Logf("%s: tools/list=%v", run, want)
	}
	checkCatalog("before-disable", update.Key)
	disabled := decodeData[domain.InstanceAssignment](t, admin("DELETE", assignmentPath, nil, 200))
	if disabled.ID != allowed.InstanceAssignmentID || disabled.Status != domain.PolicyStatusDisabled {
		t.Fatal("instance assignment was not disabled")
	}
	checkCatalog("after-disable")
	revoked := call("revoked", "east", east, update, "caller instance has no assignment for capability")
	if revoked.EntitlementID != allowed.EntitlementID || revoked.WorkspaceAssignmentID != allowed.WorkspaceAssignmentID || revoked.InstanceAssignmentID != "" {
		t.Fatal("revocation must stop at the instance assignment")
	}

	event := func(action, id, actor string) map[string]any {
		t.Helper()
		rows := decodeData[[]auditEventResponse](t, admin("GET", "audit/events?action="+action+"&resourceId="+id, nil, 200))
		if len(rows) != 1 || rows[0].Action != action || rows[0].ResourceID != id || rows[0].Actor != actor ||
			rows[0].TenantID != "east" || rows[0].WorkspaceID != workspace {
			t.Fatalf("expected exactly one %s event for %s by %s", action, id, actor)
		}
		return rows[0].Metadata
	}
	event("permission_package.approval_requested", pending.ID, "requester")
	event("permission_package.approval_approved", pending.ID, "reviewer")
	applied := event("permission_package.applied", app.ID, "requester")
	removed := event("instance_assignment.disabled", disabled.ID, "requester")
	if applied["approvalRequestId"] != pending.ID || applied["approvalConsumedByApplicationId"] != app.ID ||
		removed["callerInstanceId"] != east.AgentID || removed["workspaceAssignmentId"] != allowed.WorkspaceAssignmentID || removed["status"] != "disabled" {
		t.Fatal("approval, application or revocation audit linkage mismatch")
	}
	t.Logf("audit verified: request -> approval -> application -> disabled assignment=%s", disabled.ID)
}

func approvalLoopUpstream(t *testing.T) (http.Handler, string) {
	t.Helper()
	if os.Getenv("AGENT_HARBOR_TEST_REAL_MCP") != "1" {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var rpc struct {
				Method, ID string
				Params     struct {
					Name      string
					Arguments map[string]string
				}
			}
			if err := json.NewDecoder(r.Body).Decode(&rpc); err != nil {
				http.Error(w, "invalid RPC", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			var result any
			switch rpc.Method {
			case "tools/list":
				result = map[string]any{"tools": []map[string]string{{"name": "update_ticket"}, {"name": "export_contracts"}}}
			case "tools/call":
				args := rpc.Params.Arguments
				if rpc.Params.Name != "update_ticket" || args["ticketId"] == "" || args["status"] == "" {
					http.Error(w, "unexpected call", 400)
					return
				}
				receipt, _ := json.Marshal(map[string]any{"source": "fixture", "updated": true, "ticketId": args["ticketId"], "status": args["status"]})
				result = map[string]any{"content": []map[string]string{{"type": "text", "text": string(receipt)}}}
			default:
				http.Error(w, "unexpected method", 400)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": rpc.ID, "result": result})
		}), "fixture"
	}

	// Bind port zero in Node itself. Never probe, reuse or terminate an existing listener.
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	cmd := exec.CommandContext(ctx, "node", "server.mjs")
	cmd.Dir = "../../scripts/real-mcp"
	cmd.Env = []string{"REAL_MCP_HOST=127.0.0.1", "REAL_MCP_PORT=0"}
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("start local Node: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		cmd.Wait()
	})
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatalf("MCP SDK failed to start; check Node and scripts/real-mcp/node_modules: %v", err)
	}
	endpoint, err := url.Parse(strings.TrimSpace(strings.TrimPrefix(line, "real MCP SDK server listening on ")))
	if err != nil || endpoint.Scheme != "http" || endpoint.Hostname() != "127.0.0.1" || endpoint.Port() == "" || endpoint.Port() == "0" || endpoint.Path != "/mcp" {
		t.Fatal("expected a loopback MCP SDK endpoint on an ephemeral port")
	}
	endpoint.Path = ""
	return httputil.NewSingleHostReverseProxy(endpoint), "real-mcp-sdk"
}
