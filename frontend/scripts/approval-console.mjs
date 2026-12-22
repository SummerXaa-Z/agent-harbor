import assert from "node:assert/strict";

const button = (scope, name) => scope.getByRole("button", { name, exact: true });
const row = (page, text) => page.getByRole("row").filter({ hasText: text });
const dialog = page => page.getByRole("dialog");
const subject = "user:support-example";

function assertTicket(status, body) {
  assert.equal(status, 200);
  assert.equal(body.jsonrpc, "2.0");
  assert.equal(body.id, "call-update_ticket");
  assert.ok(!body.error && !body.result.isError);
  assert.deepEqual(JSON.parse(body.result.content[0].text), {
    source: "real-mcp-sdk", ticketId: "T-1000", status: "triaged", updated: true,
  });
}

function assertDenied(status, body, reason) {
  assert.equal(status, 403);
  assert.equal(body.code, 403);
  assert.equal(body.error, "PERMISSION_DENIED");
  assert.equal(body.message, reason);
}

// Observe the response to an actual UI gesture. Never substitute data or bypass the form.
async function clickFor(page, control, method, path, status = 200) {
  const [response] = await Promise.all([
    page.waitForResponse(r => r.request().method() === method && new URL(r.url()).pathname === "/api/v1/" + path),
    control.click(),
  ]);
  assert.equal(response.status(), status, `${method} ${path} HTTP ${response.status()}`);
  return (await response.json()).data;
}

export async function exerciseConsole({ openPage, site, api, endpoint, requester, reviewer, westAdmin }) {
  async function login(actor, key, view) {
    const page = await openPage();
    await page.goto(site + "/#" + view);
    await page.locator("#ah2-admin-key").fill(key);
    const session = await clickFor(page, page.locator(".signin-form button[type=submit]"), "POST", "auth/login");
    assert.equal(session.actor, actor);
    return page;
  }
  const page = await login("requester", requester, "admin/tenants");
  async function go(view) {
    const url = site + "/#" + view;
    if (page.url() !== url) await page.goto(url);
  }
  const modal = dialog(page);
  const close = () => modal.waitFor({ state: "hidden" });
  for (const id of ["root", "east", "west"]) {
    await button(page, "新建租户").click();
    await page.locator("#tenant-id").fill(id);
    await page.locator("#tenant-name").fill("Demo " + id);
    if (id !== "root") await page.locator("#tenant-parent").selectOption("root");
    const tenant = await clickFor(page, button(modal, "新建租户"), "POST", "tenants", 201);
    assert.equal(tenant.id, id);
    await close();
    await row(page, "Demo " + id).first().waitFor();
  }
  console.log("UI tenants: root, east, west");
  await go("admin/registry");
  async function register(tenant, name, type) {
    await button(page, "注册资源").click();
    await page.locator("#reg-type").selectOption(type);
    await page.locator("#reg-name").fill(name);
    await page.locator("#reg-workspace").fill("ws-support");
    await modal.getByLabel("租户 ID（必填）").fill(tenant);
    if (type === "mcp") await page.locator("#reg-endpoint").fill(endpoint);
    const agent = await clickFor(page, button(modal, "注册资源"), "POST", "agents", 201);
    await close();
    const registered = row(page, name);
    if (agent.status === "draft") {
      await button(registered, "编辑").click();
      await page.locator("#edit-status").selectOption("active");
      await clickFor(page, button(modal, "保存"), "PATCH", "agents/" + agent.id);
      await close();
    }
    await registered.getByText("启用", { exact: true }).waitFor();
    return agent.id;
  }
  const east = await register("east", "East caller", "local");
  const west = await register("west", "West caller", "local");
  const target = await register("root", "Support MCP", "mcp");
  console.log("UI resources: active callers and SDK target");
  await go("admin/capabilities");
  await page.locator("#cap-target").selectOption(target);
  await button(page, "刷新能力").click();
  const tools = await clickFor(page, button(modal, "确认刷新"), "POST", `targets/${target}/capabilities:refresh`);
  await close();
  const caps = Object.fromEntries(tools.map(t => [t.key, t.id]));
  assert.deepEqual(Object.keys(caps).sort(), ["export_contracts", "search_customer", "update_ticket"]);
  for (const name of Object.keys(caps)) {
    await button(row(page, name), "详情").click();
    await page.locator("#cap-domain").selectOption("support");
    await clickFor(page, button(modal, "保存"), "PATCH", "capabilities/" + caps[name]);
    await close();
    await row(page, name).getByText("support", { exact: true }).waitFor();
  }
  console.log("UI discovery: three SDK tools classified");
  await go("user/apply");
  await page.locator("#rd-apply-caller").selectOption(east);
  await page.locator("#rd-apply-target").selectOption(target);
  await page.locator("#rd-apply-capability").selectOption(caps.update_ticket);
  await page.locator("#rd-apply-subject").fill("user:support-*");
  await page.locator("#rd-apply-region").fill("us-east");
  await page.locator("#rd-apply-request").fill("Triage demo ticket T-1000");
  const card = page.locator(".tpl-card").filter({ hasText: /support ticket triage/i });
  await card.waitFor();
  if (await button(card, "使用模板").isVisible()) await button(card, "使用模板").click();
  const approvals = "permission-packages/approval-requests";
  const pending = await clickFor(page, button(page, "提交"), "POST", approvals, 201);
  assert.equal(pending.status, "pending");
  assert.equal(pending.requestedBy, "requester");
  assert.deepEqual(pending.allowedCapabilityIds, [caps.update_ticket]);
  await page.getByText("等待审批", { exact: true }).first().waitFor();
  await go("admin/approvals");
  await button(page, "批准").waitFor();
  assert.ok(await button(page, "批准").isDisabled(), "Self approval must be disabled");
  await ask("east", east, "denied");
  console.log("UI submitted; self approval disabled and pending access denied");
  const review = await login("reviewer", reviewer, "admin/approvals");
  const approved = await clickFor(review, button(review, "批准"), "POST", approvals + "/" + pending.id + "/approve");
  assert.equal(approved.reviewedBy, "reviewer");
  assert.equal(approved.status, "approved");
  await page.reload();
  await ask("east", east, "denied");
  console.log("UI approved in a separate session; access still denied before apply");
  await go("user/apply");
  await page.reload();
  const { application } = await clickFor(page, button(page, "应用"), "POST", "permission-packages:apply", 201);
  assert.deepEqual(application.allowedCapabilityIds, [caps.update_ticket]);
  assert.equal(application.instanceAssignmentIds.length, 1);
  const [assignment] = application.instanceAssignmentIds;
  console.log("UI applied");

  await go("user/golive");
  const rpc = api + "/api/v1/mcp/agents/" + target + "/rpc";
  const observe = id => page.waitForResponse(r => r.url() === rpc && r.request().method() === "POST" &&
    r.request().postDataJSON().id === id);
  const [listed, blocked, allowed, cleanup, issued] = await Promise.all([
    observe("tools-list"), observe("call-export_contracts"), observe("call-update_ticket"),
    page.waitForResponse(r => r.request().method() === "DELETE" && r.url().startsWith(api + "/api/v1/api-keys/")),
    clickFor(page, button(page, "执行运行验证"), "POST", "agent-keys", 201),
  ]);
  const run = await allowed.request().headerValue("x-run-id");
  assert.match(run, /^ui-validation-/);
  for (const response of [listed, blocked, allowed]) {
    assert.ok(await response.request().headerValue("authorization") === "Bearer " + issued.key, "Probe must use its temporary key");
    assert.equal(await response.request().headerValue("x-admin-key"), null);
    assert.equal(await response.request().headerValue("x-run-id"), run);
    assert.equal(await response.request().headerValue("x-agentharbor-subject-id"), subject);
  }
  assert.equal(listed.status(), 200);
  assert.deepEqual((await listed.json()).result.tools.map(t => t.name), ["update_ticket"]);
  assert.deepEqual(blocked.request().postDataJSON().params, { name: "export_contracts", arguments: { format: "json" } });
  const unapproved = "capability is not approved";
  assertDenied(blocked.status(), await blocked.json(), unapproved);
  assertTicket(allowed.status(), await allowed.json());
  const revoked = (await cleanup.json()).data;
  assert.ok(revoked.id === issued.id && revoked.revokedAt);
  await page.getByText(/运行验证通过.*200.*403.*已撤销/).waitFor();
  console.log("UI validation: list [update_ticket], export 403, SDK update 200, probe key revoked");

  async function ask(tenant, caller, expected) {
    await go("user/ask");
    // Wait for the request context to populate before switching tenants.
    await page.waitForFunction(s => document.querySelector("#rd-ask-subject")?.value === s, subject);
    for (const [field, value] of Object.entries({ tenant, workspace: "ws-support", caller, target, capability: caps.update_ticket })) {
      await page.locator("#rd-ask-" + field).selectOption(value).catch(() => {
        throw Error("Cannot select " + field + " in access check for " + tenant);
      });
    }
    await page.locator("#rd-ask-subject").fill(subject);
    const check = await clickFor(page, button(page, "查询"), "GET", "access-decisions:explain");
    assert.equal(check.outcome, expected);
    assert.equal(check.request.tenantId, tenant);
    assert.equal(check.request.targetId, target);
    assert.equal(check.request.callerInstanceId, caller);
    assert.equal(check.request.capabilityId, caps.update_ticket);
    assert.equal(check.request.subjectId, subject);
    await page.getByText(expected === "allowed" ? /East caller 可以使用/ : /在.*被拒绝/).first().waitFor();
  }
  await ask("east", east, "allowed");
  await ask("west", west, "denied");
  console.log("UI decision check: east allowed, west denied");

  // The validation card creates and revokes its own key. Issue separate keys
  // in the registry so the same credential can be replayed across disable.
  await go("admin/registry");
  const keys = [];
  async function issue(name) {
    await button(row(page, name), "编辑").click();
    await page.locator("#key-ttl").selectOption("15");
    const key = await clickFor(page, button(modal, "创建短期密钥"), "POST", "agent-keys", 201);
    keys.push(key);
    await button(modal, "复制密钥").waitFor();
    await page.keyboard.press("Escape");
    await close();
    return key;
  }
  const noEntitlement = "tenant has no entitlement for capability";
  const noAssignment = "caller instance has no assignment for capability";
  async function replay(key, runId, reason) {
    const response = await fetch(rpc, {
      method: "POST", redirect: "error",
      headers: {
        Accept: "application/json", "Content-Type": "application/json", Authorization: "Bearer " + key.key,
        "X-Run-Id": runId, "X-AgentHarbor-Subject-Id": subject,
      },
      body: allowed.request().postData(),
    });
    const body = await response.json();
    if (reason) assertDenied(response.status, body, reason);
    else assertTicket(response.status, body);
  }
  try {
    const eastKey = await issue("East caller");
    const westKey = await issue("West caller");
    await replay(eastKey, "before");
    await replay(westKey, "sibling", noEntitlement);
    console.log("API replay with UI-issued keys: east 200, west 403");

    await go("admin/capabilities");
    await page.reload();
    await button(page.locator(".cap-row").filter({ hasText: "east" }), "管理").click();
    const instance = modal.locator(".chain-indent .cap-row").filter({ hasText: "East caller" });
    const disabled = await clickFor(page, button(instance, "停用"), "DELETE", "instance-assignments/" + assignment);
    assert.equal(disabled.status, "disabled");
    await instance.getByText("已停用", { exact: true }).waitFor();
    await page.keyboard.press("Escape");
    await close();
    await ask("east", east, "denied");
    console.log("UI disabled east instance assignment; decision check denied");
    await replay(eastKey, "after", noAssignment);
    console.log("API same east key and payload after disable: 403");
  } finally {
    await Promise.all(keys.map(async key => {
      const response = await fetch(api + "/api/v1/api-keys/" + key.id, {
        method: "DELETE", redirect: "error", headers: { "X-Admin-Key": requester },
      });
      const { data } = await response.json();
      assert.ok(response.ok && data.id === key.id && data.revokedAt, "Replay key cleanup failed");
    }));
  }

  await go("admin/traces");
  const filter = page.locator("#audit-type");
  const search = page.locator("#audit-search");
  const details = button(page.getByRole("table"), "详情");
  async function readDetail(control, owner = page) {
    await control.click();
    const record = JSON.parse(await dialog(owner).locator('pre[aria-label="结构化记录"]').textContent());
    await owner.keyboard.press("Escape");
    await dialog(owner).waitFor({ state: "hidden" });
    return record;
  }
  await filter.selectOption("trace");
  await search.fill(subject);
  await details.nth(5).waitFor();
  assert.equal(await details.count(), 6);
  const traces = [];
  for (const control of await details.all()) traces.push(await readDetail(control));
  const listTrace = traces.find(t => t.routeKey === "tools/list");
  assert.ok(listTrace?.id && listTrace.runId === run && listTrace.decision === "allowed");
  assert.equal(listTrace.callerAgentId, east);
  assert.equal(listTrace.targetAgentId, target);
  assert.equal(new Set(traces.map(t => t.id)).size, traces.length);
  function checkCall(runId, tool, reason) {
    const matches = traces.filter(t => t.runId === runId && t.routeKey === "tools/call" && t.capabilityId === caps[tool]);
    assert.equal(matches.length, 1, "Expected one trace for " + runId + " " + tool);
    const [trace] = matches;
    const sibling = runId === "sibling";
    assert.ok(trace.id && trace.targetAgentId === target && trace.subjectId === subject);
    assert.equal(trace.tenantId, sibling ? "west" : "east");
    assert.equal(trace.workspaceId, "ws-support");
    assert.equal(trace.callerAgentId, sibling ? west : east);
    assert.equal(trace.callerInstanceId, trace.callerAgentId);
    assert.equal(trace.decision, reason ? "denied" : "allowed");
    assert.equal(trace.upstreamAttempts ?? 0, reason ? 0 : 1);
    assert.equal(trace.upstreamStatus ?? 0, reason ? 0 : 200);
    if (reason) assert.equal(trace.reason, reason);
    else {
      assert.equal(trace.instanceAssignmentId, assignment);
      assert.ok(application.tenantEntitlementIds.includes(trace.entitlementId));
      assert.ok(application.workspaceAssignmentIds.includes(trace.workspaceAssignmentId));
    }
    return trace;
  }
  const granted = checkCall(run, "update_ticket");
  checkCall(run, "export_contracts", unapproved);
  checkCall("before", "update_ticket");
  const sibling = checkCall("sibling", "update_ticket", noEntitlement);
  const after = checkCall("after", "update_ticket", noAssignment);
  assert.equal(after.entitlementId, granted.entitlementId);
  assert.equal(after.workspaceAssignmentId, granted.workspaceAssignmentId);
  assert.ok(!after.instanceAssignmentId);
  console.log("UI audit: six traces linked; allowed attempts 1, denied attempts 0");

  await filter.selectOption("all");
  async function event(action, resource, actor) {
    await search.fill(action);
    const entry = await readDetail(button(row(page, resource), "详情"));
    assert.equal(entry.action, action);
    assert.equal(entry.actor, actor);
    assert.equal(entry.resourceId, resource);
    assert.equal(entry.tenantId, "east");
    assert.equal(entry.workspaceId, "ws-support");
    return entry.metadata;
  }
  await event("permission_package.approval_requested", pending.id, "requester");
  await event("permission_package.approval_approved", pending.id, "reviewer");
  const applied = await event("permission_package.applied", application.id, "requester");
  assert.equal(applied.approvalRequestId, pending.id);
  assert.equal(applied.approvalConsumedByApplicationId, application.id);
  const removed = await event("instance_assignment.disabled", assignment, "requester");
  assert.equal(removed.callerInstanceId, east);
  assert.equal(removed.workspaceAssignmentId, granted.workspaceAssignmentId);
  assert.equal(removed.status, "disabled");
  console.log("UI audit: request, review, application and disabled assignment linked");

  const scoped = await login("west-admin", westAdmin, "admin/traces");
  await scoped.locator("#audit-type").selectOption("trace");
  const visible = button(scoped.getByRole("table"), "详情");
  assert.equal((await readDetail(visible, scoped)).id, sibling.id);
  console.log("UI west admin: only west denial visible in traces");
}
