# Changelog

All notable public changes to AgentHarbor will be documented in this file.

This project uses Keep a Changelog-style sections and semantic versioning for tagged releases.

## [Unreleased]

### Added

- Local spool inspection for `harbor audit`, `harbor why`, and `harbor review` (`--local` / `--spool DIR`), plus `--json` output on `why` and `review`, wrapper `toolName` aggregation in `review`, and explicit `outcome: "denied"` on denied wrapper spool records.

- Read-only wrapper audit backlog status and a local indicator when an audit write failed.

- Disposable stdio audit quickstart and explicit registry ID binding for automatic wrapper setup.

- Local `harbor wrap add/remove` with explicit policy selection, workspace-scoped installation checks, private recovery state, conflict detection and recoverable file writes.

- M2 wrapper audit synchronization: bounded `harbor sync` batches with retained spool/checkpoints and replay, authenticated atomic/idempotent ingestion, source/outcome/tool-name persistence and audit display. See [operating and reliability boundaries](docs/engineering/wrapper-audit-sync.md).

## [0.6.2] - 2026-10-03

### Changed

- `internal/httpapi/server.go` is split into 11 domain files (PR #428). The 8,382-line catch-all became a 556-line wiring core plus `system`, `registry`, `policies`, `capabilities`, `permission_applications`, `permission_readiness`, `permission_approvals`, `visibility`, `grant_chain`, `data_plane`, and `observability`, closing the code-evaluation round's top maintainability finding. The move was mechanical and verified with exact line-multiset accounting (zero lines lost or duplicated); behavior, routing, and contracts are unchanged. The frontend localization guard tests now scan the whole `internal/httpapi` package instead of a single file, so future moves cannot silently drop guarded copy.
- Every console API request now carries a default 15-second timeout (PR #430). `requestSignal()` combines `AbortSignal.timeout` with an optional caller-provided signal via `AbortSignal.any` and is applied to all three raw fetch sites (the request core, the JSON health probes, and the subject-header CORS probe). A timeout abort classifies as a network failure, so a hung backend degrades through the existing stale-data and fallback paths instead of leaving the request pending indefinitely.

### Added

- Console error boundaries (PR #430): an app-scope boundary around the console root and a route-keyed view-scope boundary around each page. A render failure in any single view now shows a localized fallback card (explanatory hint, the error message, and a working reload action) instead of a white screen; the shell and navigation stay alive, and switching away and back starts a fresh page. Verified in a browser against an injected render throw.
- A frontend lint gate (PR #430): oxlint with the correctness category runs in `make check`, `make release-check`, and CI ahead of the test step. Enabling it surfaced 20 findings, all fixed — dead imports, variables, and functions; three unstable `useMemo`s; and seven `exhaustive-deps` completions, including a latest-ref pattern in `useAccessHandoffController` that keeps its fetch effect keyed on the primitive filter key while reading the live filter.
- Unit tests for credential encryption (PR #429, internal-security-audit follow-up): round trip, nonce uniqueness, ciphertext-plaintext separation, wrong-key and tamper detection, truncated or wrong-size keys, and authenticated-but-not-JSON payloads for `EncryptCredentials`/`DecryptCredentials` in `internal/security` (own-package coverage 41.4% → 65.5%). The tests pin the deliberate empty-blob short-circuit ahead of key validation.
- An engineering documentation map (PR #427): `docs/engineering/architecture.md` gains a technical map and an API reference, and the README front door is slimmed (559 → 217 lines) to route readers by intent.

### Fixed

- The last three console data hooks without race guards are guarded (PR #430): `useDailyMetrics`, `useAdminAudit`, and `useConnectionDiagnostics` now use the same monotonic run-id pattern as their 14 siblings, so a slow earlier request can no longer overwrite a newer one's rows — most visibly the audit timeline when switching ranges — and connection diagnostics cannot clear its checking state for a superseded run.

## [0.6.1] - 2026-10-03

### Fixed

- Resource lists no longer silently swap in sample rows when a refresh request transiently fails (external evaluation round 7, finding E7-03, PR #423). `loadConsoleData` previously fell back per collection to fabricated sample rows on network errors, so one dropped GET could replace a live console's agents, grants, or audit views with sample data until a manual reload. A transient failure now retains the previous real rows, a new "stale" data status (distinct from "sample") drives a 「数据可能未更新 / Data may be outdated」 chip and banner with a retry action, and console reads send `cache: "no-store"` so a cached response can never masquerade as a refresh. Sample rows can still appear before the first successful load, and everything still resets on sign-out.
- The cockpit environment checks state their actual scope (external evaluation round 7, finding E7-04, PR #424). The "All registered targets reachable / 已注册目标均可访问" line overclaimed: the automatic check probed the preferred target plus at most four other registered targets — warn-only, and skipped entirely when the backend lacks the `target_probe_v1` capability — so the claim was unfounded whenever probes were unsupported or more than five targets were registered. The automatic check is now scoped to the preferred target (the MCP tool-service row reads 「主目标 {endpoint} 在 … 毫秒内响应 / Preferred target {endpoint} answered in …」), the environment-health row covers the management catalog only (「管理目录正常 / Management catalog healthy」), and the cockpit risk card no longer lists unreachable non-preferred targets. Per-target verification remains available in resource management's 「测试连接 / Test connection」, and the probe-failure fix guidance points there.

### Added

- The round-7 external evaluation record is archived with its triage in `docs/product/0.4.0-console-eval.md` (PR #422): functional pass on the released v0.6.0 baseline — main journey 10/10, readiness 11/11 with zero blocking items, the three specializations (per-holder views, grant-chain modal, handoff-config audit) correct, mobile 375/390px covered, and security behaviors verified. Time-to-first-report was missed (~1h55m) on two environment issues rather than product ones; the EN spot-check and free exploration were deferred to the next round, which also refreshed the roadmap and README status for v0.6.0.

## [0.6.0] - 2026-10-02

### Added

- Per-holder views, backend core (issue #16 family): a managed admin identity can be bound to a set of caller agents via `ownedAgentIds` on `POST /api/v1/admin-identities` and `PATCH /api/v1/admin-identities/{id}` (whole replacement, platform administrators only). Once bound, that identity's user surface is narrowed server-side to its owned callers — every permission-package journey endpoint (drafts, preflight, apply, approval requests, readiness, access handoff, tokens) and the management access-profile variant return `403 HOLDER_SCOPE_DENIED` for callers outside the binding, and the approval-request / application / agent-key lists are post-filtered to owned callers. Rebinding takes effect on the next request (no session caching). Empty bindings keep the existing tenant-scope semantics, so upgrading is non-breaking; `security_reviewer` identities can also be bound (their approval queue stays management-wide). Bindings validate that every agent exists inside the identity's own management range (platform unrestricted, tenant-scoped roles limited to their tenant), each change emits an `admin_identity.updated` audit event carrying added/removed agent ids and the owned count (no key material), and the console session response reports `holderAgentIds` for bound non-platform identities. Demo mode and platform administrators are unaffected. Adds schema migration 016 (`admin_identities.owned_agent_ids`).
- Console wiring for per-holder views (issue #16 family, console half): the console session consumes `holderAgentIds`, so a bound non-platform identity sees 「持有 N 个调用方 / Holder scope: N callers」 in the sidebar, and the user-surface caller selector, access-context options, and journey views (access query, request access, my permissions, go-live) only offer its owned callers — defense in depth on top of the server-side narrowing, and rebinds take effect on the next page load. The admin identities page shows each identity's holder count (「持有 N 个调用方 / N holders」 or 「未绑定持有调用方 / No holder binding」) with an 「持有调用方 / Edit holders」 modal where platform administrators multi-select local caller agents to rebind (whole-replacement PATCH, success toast); bootstrap identities stay read-only. A stale cached context outside the binding renders the dedicated bilingual `HOLDER_SCOPE_DENIED` message (fallback + dedicated copy + server detail in zh, dedicated copy + detail in en) instead of a generic error. Demo mode is unchanged: no holder line and the full caller list.

## [0.5.3] - 2026-10-01

### Added

- Access-handoff config interactions are now auditable (external evaluation round 3, finding 6): `POST /api/v1/permission-packages/access-handoff/events` records `access_handoff.config_viewed` / `access_handoff.config_copied` audit events when the console user previews or copies the handoff configuration. The endpoint validates the same readiness scope as token creation (409 `ACCESS_HANDOFF_NOT_READY` / `ACCESS_HANDOFF_CHANGED` on stale or blocked handoffs) and its metadata carries identifiers only — the artifacts hold placeholders, and no secret reaches the audit trail. The go-live handoff card makes the MCP client config preview opt-in again (「预览技术细节 / Preview technical details」), so every reveal is a deliberate, audited action, and both copy paths (the copy button and the code block's copy) report `config_copied`.

## [0.5.2] - 2026-10-01

### Added

- Grant-chain removal endpoints (issue #413): `DELETE /api/v1/tenant-entitlements/{id}`, `DELETE /api/v1/workspace-assignments/{id}`, and `DELETE /api/v1/instance-assignments/{id}` map to a status transition (`enabled` → `disabled`) rather than row deletion — applied permission packages keep the row ids they recorded, the audit trail survives, and runtime decisions already skip disabled rows at every level. Parents refuse with `409 GRANT_CHAIN_CHILDREN_ACTIVE` while enabled children still reference them, so narrowing a grant wider than a package proceeds leaves-first with nothing left silently inert (external evaluation round 6, finding 41's triage surfaced the missing removal path). Each removal emits a `tenant_entitlement.disabled` / `workspace_assignment.disabled` / `instance_assignment.disabled` audit event mirroring the created-event metadata. This unblocks the v0.5.1 go-live notice's recovery guidance ("narrow the conflicting grants and re-run") at the API level.
- Console wiring for grant-chain removal (issue #413 follow-up): the capability-governance grants card gains a per-chain "管理 / Manage" action opening a three-layer chain-detail modal (tenant entitlement → workspace assignments → caller assignments) with per-layer status chips and disable buttons. Disabling runs leaves-first and the modal stays derived from live data, so each layer flips to 已停用/Disabled in place after the refresh; a `GRANT_CHAIN_CHILDREN_ACTIVE` refusal renders as explicit per-layer guidance (disable the enabled children first) in both Simplified Chinese and English.

## [0.5.1] - 2026-10-01

### Fixed

- The go-live runtime validation no longer dead-ends when the denied probe is not rejected by the gateway — a pre-existing grant wider than the package lets the blocked capability through (external evaluation round 6, finding #41). The allowed probe still runs so its run record lands, and the console names the capability that was let through with the observed versus expected status plus the recovery path, instead of aborting the sequence silently and leaving readiness unexplained.
- The cockpit fix-guidance modal for unreachable targets carries each target's classified probe failure (for example `UPSTREAM_CONNECT_ERROR` with the underlying dial error), matching the registry test-connection modal instead of showing only the name and endpoint (round 6, finding #42).

### Added

- The round-6 external evaluation record is archived with its same-day triage in `docs/product/0.4.0-console-eval.md`: verdict 有条件通过 (conditional pass) on the v0.5.0 released baseline, measured time-to-first-report 25m14s end-to-end (9m21s clean re-walk) against the 30-minute goal, both notification phase-2 specializations passed strongly, all thirteen regression checks (R1–R13) passing, mobile 375/390px covered page by page. Two non-blocking findings: #41 (medium — runtime validation silently aborts when the deny probe does not return 403, e.g. caller grants wider than the package) and #42 (low — cockpit fix-guidance modal lacks the per-target classified technical reason).

## [0.5.0] - 2026-10-01

### Added

- Notification phase 2 (plan `docs/engineering/0.5.0-notification-phase2-plan.md`): the notification center now covers handoff-token lifecycle — an Access Handoff token that has expired or been revoked raises a user-side notification (masked prefix, transition time, deep link to go-live) derived from the polled key list. The two structural empty-state environment notifications (no registered MCP target, no permission applications) are now derived from live counts refreshed on the 15-second poll instead of the environment-check snapshot, so they clear the moment the condition resolves instead of lingering unread (round 5, finding #40). Probe-dependent environment rows stay snapshot-derived; server-side active push of target unreachability and token-expiry audit events remain documented non-goals.

### Changed

- Dependency update (PR #409): the `scripts/real-mcp` workspace override for hono moves 4.13.5 → 4.13.12, clearing npm advisory GHSA-hxh3-vqpv-xpqv (moderate XSS in hono <4.13.7, reachable through `@modelcontextprotocol/sdk`) so `make dependency-audit` passes again.

## [0.4.1] - 2026-09-30

### Fixed

- The approval detail now lists the capabilities a request allows, not only the template's denied guardrails. The built-in templates carry deny-only guardrails while the concrete allow list lives in the request snapshot, so the snapshot's allowed keys are merged in as success rows next to the guardrails, and the pending-approval notification's allow/deny counts match (external evaluation round 5, finding #38, PR #406).
- The MCP client config copied from Access Handoff now carries a full URL with the console's configured API base instead of a relative path, matching the shell snippet on the same card. The `${AGENT_HARBOR_TOKEN}` placeholder is untouched and the backend artifact stays origin-agnostic (round 5, finding #39, PR #406).
- Scenario and demo gates no longer leak their servers. The Makefile wrapper and scenario scripts build the API once and run the binary directly instead of `go run` (whose parent-only kill orphans the compiled server holding its port), node subprocesses exec, and port-listener TERM/KILL fallbacks run after every scenario, so local gates are re-runnable without sweeping orphaned processes (PR #405).

### Changed

- Dependency updates (PRs #383–#385): chi 5.3.2 and a pgx minor bump on the Go side; vite 8.3.1, React 19.3, @vitejs/plugin-react 6.1.1, lucide-react 1.48 with matching @types on the frontend; and TypeScript 7.0.2, whose production build output is byte-identical to the TypeScript 6 build.

### Added

- The round-5 external evaluation record is archived with its same-day triage in `docs/product/0.4.0-console-eval.md`: verdict 通过, measured time-to-first-report ≈ 17m54s against the 30-minute goal, all ten regression checks passing, and mobile 375/390px covered page by page.

## [0.4.0] - 2026-09-30

### Added

- The web console ships a redesigned dual-surface console (0.4.0). The empty hash now opens an entry page choosing between the user workbench (permission apply, access query, go-live check, my records) and the admin console (cockpit, approvals, capability governance, resource registry, tenants, access policies, route rules, runtime audit, administrators). A ⌘K / Ctrl+K command palette reaches every page, high-frequency actions, and recently updated agents and approval requests. A notification center derives pending approvals (admin side), approval outcomes (requester side), and environment-check failures from live APIs: 15-second polling paused while the tab is hidden, read state persisted locally and synced across tabs, unread counts on the bell and the surface switch. The layout collapses below 860px. Token values stay masked everywhere; the redesign never renders one-time secrets.
- `GET /api/v1/metrics/daily` counts gateway decisions (allowed, denied, deny rate) and audit events per local day for 1–30 days with a caller-supplied UTC offset. Counting runs server-side over the same visibility rules as the audit and trace lists, days without activity are zero-filled, and a `truncated` flag marks windows past the row cap. Advertised as `metrics_daily_v1`.
- `POST /api/v1/targets/{targetId}:probe` checks a registered MCP target with the same `tools/list` request as a capability refresh, without writing capabilities or audit events. Reachability failures come back as results with a classified `UPSTREAM_*` code, HTTP status, tool count, and duration, and the reported endpoint drops any userinfo. Advertised as `target_probe_v1`.
- `GET /api/v1/audit/events` and `GET /api/v1/audit/traces` accept RFC3339 `since` (inclusive) and `until` (exclusive) bounds; trace listing also accepts an optional `limit` (1–500) that keeps the newest traces.
- `GET /api/v1/self/access-profile` gives any agent key a read-only view of its own effective boundary: caller identity, key kind and expiry, per-target capability lists evaluated with the same decision engine as the governed data plane, and for Access Handoff tokens the application binding (target, subject selector, allowed capabilities). A non-matching subject stays rejected, so a handoff token can never discover capabilities beyond its binding.
- The go-live page gains a runtime-validation journey: when the runtime-records check is still blocking, the console offers a controlled run that creates a temporary agent key, issues one allowed and one denied gateway call for the applied package's probes (denied probe skipped when the template blocks nothing), and revokes the key immediately after. This removes the bootstrap deadlock where issuing a short-lived token required run records that required a token (external evaluation round 4, finding #25).
- `SECURITY.md` documents the deployment boundary the gateway depends on: an MCP upstream must only be reachable from the gateway network, with verification steps, because a directly reachable upstream accepts MCP calls with no policy or audit (round 4, finding #26).
- The round-4 external evaluation report is archived at `docs/product/0.4.0-console-eval.md` with the same-day triage.
- The redesigned console has a not-found page: hashes shaped like redesign routes that match no view (`#/user/applyx`, `#/nonsense`) render a 404 with the attempted path and links back, instead of silently loading the legacy console or resetting to the surface home (round 4, finding #27). Deep-linked ids that match no loaded record say so — capability governance shows a notice for an unknown `?target=`, the approvals list for an unknown `?id=` — and the capability target is adopted from the URL once agents load instead of being dropped before the first render.
- Admin lists surface state that used to be invisible: the registry header counts active entries separately from registered ones when they differ, probing or acting on a disabled agent explains that it is inactive first, and the command palette marks recent agents as draft or inactive instead of showing every row as live (round 4, findings #28, #29, #31).
- Template summaries translate per language in the redesigned console: the four built-in permission templates show Chinese copy under zh-CN while anything else falls back to the server's English summary (round 4, finding #35).
- The admin traces list pairs every summarized decision with a details action opening the same JSON payload modal as the trace detail view (round 4, finding #37).
- The go-live export button refreshes the readiness snapshot before exporting, so the report no longer lags behind a just-completed runtime validation (round 4, finding #32).

### Changed

- Governed MCP routes now answer protocol lifecycle methods locally: `initialize`, `ping`, and `notifications/*` receive gateway-synthesized responses so standards-compliant MCP clients can connect, while `tools/list` stays filtered to authorized capabilities and no lifecycle request is forwarded upstream. Explicit route-policy decisions keep precedence (an `allow` policy on `initialize` still proxies upstream, a `deny` policy still rejects), and Access Handoff tokens stay bounded by their application's subject and target binding.

### Fixed

- Permission previews no longer read unclassified capabilities as template decisions: capabilities blocked only because they have no data domain render separately from by-design blocks, with a notice explaining that templates match by data domain and a deep link to capability governance (external evaluation round 4, finding #24). Template cards count such capabilities, and capability governance warns when approved capabilities are still unclassified. Classification itself stays mandatory — nothing is auto-assigned.
- Editing an applied permission package's snapshot fields (region, request text, subject selector, requested capability) now detaches the consumed approval so the page falls back to the normal submit flow and can raise a fresh approval request from the current edits, instead of showing "needs approval" with no submit entry (round 4, finding #33). The bound approval's scope now covers the full request snapshot, matching the backend's own attachment rule.
- Registering a target requires the tenant to exist first when the workspace endpoint would otherwise be checked: the validation message now points at tenant creation instead of a bare endpoint error (round 4, finding #30).
- Request-access deep links bind the approval by request id instead of filtering the list by the URL's caller/target/template, which could miss the request when the link was built from a stale context and leave the page showing "fields incomplete" instead of the approval's real state; an unknown id now says so instead of failing silently (round 4, journey step 7).
- A limited audit event list now returns the newest events (still in ascending order) instead of the oldest ones, so recent-activity views no longer freeze at the first events ever written.
- Data-plane authentication failures are now diagnosable: a token that matches a stored key but is dead reports whether it has been revoked or has expired, so developer tooling can distinguish the recovery path. Guessed tokens keep the generic invalid message.
- Access Handoff copy artifacts now carry the concrete `subjectId` from the validated handoff query in `mcpClientConfig` and `runtimeRequestExample` headers instead of a `<subject-id-matching-selector>` placeholder, so a developer can issue their first governed request from the card alone.

### Removed

- The legacy console is retired (0.4.0 redesign D1). The redesign at `#user/*` / `#admin/*` is the only console: the entry page no longer links to the old one, and the old lazy-loaded tree (controller, views, hooks, and its stylesheet — 58 source files) is deleted. Old bare hashes redirect to their redesign successors so bookmarks keep working (`#ask` → `#user/ask`, `#evidence` → `#user/golive`, `#ai-admin` → `#admin/approvals`, `#admin-access` → `#admin/admin`, and the other legacy nav keys); bare hashes with no successor land on the not-found page instead of a dead console. The legacy-only test suite (36 files) goes with it; guards that watched the old render paths now watch the redesign views.

## [0.3.0-dev-preview] - 2026-09-18

### Added

- Access Query now answers tenant/workspace-scoped access questions with a readable decision chain, effective data scopes, recent-query refresh, and a safe handoff into Permission Changes.
- Access Handoff now delivers bounded MCP configuration, prompt guidance, one-time short-lived tokens, revocation controls, and audit references from a ready permission-package application.
- Exact `requestedCapabilityId` provenance now stays attached from permission draft and approval through application, readiness, report, handoff, token creation, and governed runtime use.
- Capability governance now supports explicit permission-package data-domain classification for `crm`, `support`, `analytics`, and `audit`.
- PostgreSQL migrations 014 and 015 persist Access Handoff token bindings and exact requested-capability provenance.

### Changed

- Permission Changes now presents one primary operator journey with field-level readiness guidance, safer Access Query handoff context, responsive command sheets, and clearer completion exits.
- Built-in permission-package templates are version 2 and fail closed for missing, unsupported, mixed, contradictory, or explicitly denied capability domains.
- Tenant administrators may diagnose active ancestor-owned targets, but only administrators with the required management scope can start the corresponding permission change.
- Legacy empty `requestedCapabilityId` requests remain bundle-scoped; a legacy single-capability application is reused for an exact query only when its immutable capability and scope boundary is fully equivalent.

### Security

- Permission-package apply now binds the reviewed approval and capability fingerprints inside the repository transaction, using row locks in PostgreSQL so concurrent drift rolls back approval consumption, grants, application, and audit writes.
- Access Handoff tokens now fail closed on subject, target, template-version, allowed-capability, and live capability drift, including `tools/list`, tool calls, generic MCP methods, and OpenAPI routes.
- JSON, MCP input, upstream redirect, data-scope, race-detector, fuzz, PostgreSQL race, and dependency-vulnerability gates were expanded for the release path.
- Go toolchain bumped to 1.25.13 to remediate standard-library advisories GO-2026-6089, GO-2026-6090, and GO-2026-6218 reported by release dependency scanning.
- Demo MCP service transitive dependencies `fast-uri`, `qs`, and `hono` pinned to patched versions through pnpm workspace overrides after the same scan.

### Fixed

- Access Query selection no longer silently replaces stale explicit resources or combines callers, targets, and capabilities from incompatible scopes.
- Stale or invalid Access Handoff tokens no longer return a misleading successful empty tool list or reach the upstream target before rejection.
- Permission-package history, readiness, and handoff lookups no longer mix exact capability applications with legacy bundle applications.

## [0.2.0-dev-preview] - 2026-07-09

### Added

- 2026-07-09: Added v0.2 developer-preview phase closeout docs and draft release notes, and updated the roadmap to separate current developer-preview scope from the next Access Handoff stage.
- 2026-07-09：新增 v0.2 开发者预览阶段封口文档和发布说明草稿，并更新路线图，将当前开发者预览范围与下一阶段 Access Handoff 分开。
- 2026-07-09: Added `make evaluation-readiness`, an external evaluator pack generator, and a product guide for measuring fresh-checkout `time-to-first-report`, blocker, and acceptance-report digest feedback.
- 2026-07-09：新增 `make evaluation-readiness` 外部评估材料生成入口，并补充产品评估指南，用于记录全新检出后的 `time-to-first-report`、阻塞点和验收报告摘要反馈。
- 2026-07-09: Evaluation readiness packs now include an environment snapshot and a `make check` gate that verifies the generated evaluator handoff files.
- 2026-07-09：评估材料包现在包含环境快照，并新增纳入 `make check` 的生成文件检查门禁。
- 2026-07-09: Makefile and local browser scenario gates now resolve pnpm through `scripts/pnpm.sh`, selecting a pnpm 10.x executable for the target package while keeping `PNPM=...` and `AGENT_HARBOR_PNPM_BIN` overrides available.
- 2026-07-09：Makefile 和本地浏览器场景门禁现在通过 `scripts/pnpm.sh` 解析 pnpm，为目标 package 选择 pnpm 10.x，同时保留 `PNPM=...` 和 `AGENT_HARBOR_PNPM_BIN` 覆盖入口。
- 2026-07-09: CI now publishes a stable `Frontend` aggregate check after the Node 24 and Node 26 frontend matrix passes, keeping branch protection aligned with the matrix workflow.
- 2026-07-09：CI 现在会在 Node 24 和 Node 26 前端矩阵通过后发布稳定的 `Frontend` 聚合检查，保证分支保护与矩阵 workflow 一致。
- 2026-07-08: OpenAPI proxy relative paths now reject decoded traversal markers before preparing upstream requests.
- 2026-07-08：OpenAPI 代理相对路径现在会在准备上游请求前拒绝解码后的目录穿越标记。
- 2026-07-08: Agent-key-protected MCP RPC requests now require `application/json` before gateway authorization and runtime trace recording.
- 2026-07-08：Agent Key 保护的 MCP RPC 请求现在会在网关授权和运行记录写入前要求 `application/json`。
- 2026-07-08: Management MCP JSON-RPC requests now require `application/json` and reject request bodies larger than 1 MiB before parsing.
- 2026-07-08：Management MCP JSON-RPC 请求现在要求 `application/json`，并会在解析前拒绝超过 1 MiB 的请求体。
- 2026-07-08: HTTP panic recovery now returns the standard JSON error envelope with `INTERNAL_ERROR` instead of a plain-text 500 response, and recovery logs omit panic values.
- 2026-07-08：HTTP panic recovery 现在返回标准 JSON 错误 envelope 和 `INTERNAL_ERROR`，不再返回纯文本 500，recovery 日志也不记录 panic 具体值。
- 2026-07-08: Permission package approval scenario now uses report-ref local naming while preserving the backend acceptance report field.
- 2026-07-08：权限包审批场景现在使用 report-ref 局部命名，同时保留后端验收报告字段。
- 2026-07-08: Core journey scenario failure output now uses runtime-record wording and has a release-script guard against old trace phrasing.
- 2026-07-08：核心旅程场景失败输出现在使用运行记录表述，并为发布脚本增加旧 trace 文案防回流检查。
- 2026-07-08: Ask access journey internals now use record naming for local tone helpers while preserving the backend decision detail field.
- 2026-07-08：访问查询旅程内部现在使用 record 命名的本地 tone helper，同时保留后端判定详情字段。
- 2026-07-08: Console types now remove the unused legacy acceptance-run type alias while preserving the existing runtime data field.
- 2026-07-08：控制台类型现在移除未使用的旧上线验收运行类型 alias，同时保留现有运行数据字段。
- 2026-07-08: Console metrics now remove unused legacy runtime metric compatibility aliases and keep runtime-record naming as the single helper.
- 2026-07-08：控制台指标现在移除未使用的旧运行指标兼容 alias，统一使用 runtime-record 命名 helper。
- 2026-07-08: Console presenters now remove the unused legacy access-decision tone alias and keep record naming as the single helper.
- 2026-07-08：控制台 presenter 现在移除未使用的旧访问判定 tone alias，统一使用 record 命名 helper。
- 2026-07-08: Ask access journey helpers now remove unused legacy access-query compatibility exports in favor of decision-record naming.
- 2026-07-08：访问查询旅程 helper 现在移除未使用的旧访问查询兼容导出，统一使用 decision-record 命名。
- 2026-07-08: Permission application section translations now omit the unused `section.permissionApplicationEvidence` alias.
- 2026-07-08：权限应用区块翻译现在移除未使用的 `section.permissionApplicationEvidence` alias。
- 2026-07-08: Navigation translations now omit unused `nav.evidence`, `navDetail.evidence`, and `page.evidence` aliases while route compatibility remains in `consoleNavigation`.
- 2026-07-08：导航翻译现在移除未使用的 `nav.evidence`、`navDetail.evidence` 和 `page.evidence` alias，旧路由兼容仍保留在 `consoleNavigation`。
- 2026-07-08: Cockpit key-message translations now omit unused `text.cockpitKeyMessageEvidence*` aliases.
- 2026-07-08：驾驶舱关键信息翻译现在移除未使用的 `text.cockpitKeyMessageEvidence*` alias。
- 2026-07-08: Runtime and trace record translations now expose only `runtimeRecords` and `traceRecords` keys.
- 2026-07-08：运行记录和追踪记录翻译现在只暴露 `runtimeRecords` 与 `traceRecords` key。
- 2026-07-08: Acceptance report translations now expose only `acceptanceReport*` keys for report export messages.
- 2026-07-08：验收报告导出翻译现在只暴露 `acceptanceReport*` key。
- 2026-07-08: AI Admin journey translations now expose only `journey.aiAdmin.record.*` keys for acceptance records.
- 2026-07-08：AI Admin 旅程翻译现在只用 `journey.aiAdmin.record.*` key 表达验收记录。
- 2026-07-08: Acceptance history translations now expose only `acceptanceHistory` keys.
- 2026-07-08：历史验收翻译现在只暴露 `acceptanceHistory` key。
- 2026-07-08: Acceptance concept translations now expose only `concept.acceptanceMaterials*` keys.
- 2026-07-08：验收材料概念翻译现在只暴露 `concept.acceptanceMaterials*` key。
- 2026-07-08: Runtime history status translations now expose only `status.record*` keys.
- 2026-07-08：运行历史状态翻译现在只暴露 `status.record*` key。
- 2026-07-08: Access-query translations now expose only `ask.recordLayer.*` and `ask.recordMessage.*` keys for decision records.
- 2026-07-08：访问查询翻译现在只暴露 `ask.recordLayer.*` 与 `ask.recordMessage.*` 判定记录 key。
- 2026-07-08: First-run setup translations now use the `confirm-status` step without older status-step aliases.
- 2026-07-08：首次接入翻译现在统一使用 `confirm-status` 步骤，移除旧状态步骤 alias。
- 2026-07-08: AI Admin journey translations now expose `journey.aiAdmin.record.*` keys.
- 2026-07-08：AI Admin 旅程翻译现在提供 `journey.aiAdmin.record.*` key。
- 2026-07-08: System self-check runtime summary internals now use runtime-record naming.
- 2026-07-08：系统自检运行摘要内部命名现在统一为运行记录口径。
- 2026-07-08: Access-query and tenant-profile styles now use `access-*-records` class names for runtime record sections.
- 2026-07-08：访问查询和租户访问画像样式现在使用 `access-*-records` 类名表达运行记录区域。
- 2026-07-08: Permission request acceptance-detail styles now use `approval-records` class names instead of older class names.
- 2026-07-08：权限变更验收明细样式现在使用 `approval-records` 类名，替换旧类名。
- 2026-07-08: Core and AI Admin journey evaluators now use runtime-record helper names while preserving existing step keys.
- 2026-07-08：核心链路和 AI Admin 旅程评估器现在使用运行记录 helper 命名，同时保持现有 step key 兼容。
- 2026-07-08: Runtime history status labels now use `status.record*` translation keys.
- 2026-07-08：运行历史状态标签现在使用 `status.record*` 翻译 key。
- 2026-07-08: Production console presenter internals now use runtime-record and approval-record local names while preserving the backend readiness fields.
- 2026-07-08：生产控制台 presenter 内部现在使用运行记录和审批记录本地命名，同时保持后端 readiness 字段兼容。
- 2026-07-08: Permission-package acceptance report types now prefer `AcceptanceReport` record names while keeping older production-report aliases compatible.
- 2026-07-08：权限包验收报告类型现在优先使用 `AcceptanceReport` 记录命名，同时保留旧 production-report alias 兼容。
- 2026-07-08: Frontend acceptance history now uses `AcceptanceRun` as the primary runtime-history type while keeping the existing `evidenceRuns` data field compatible.
- 2026-07-08：前端验收历史现在以 `AcceptanceRun` 作为运行历史主类型，同时保持现有 `evidenceRuns` 数据字段兼容。
- 2026-07-08: Access-decision presenter helpers now prefer `accessDecisionRecordTone` while keeping the older tone helper alias compatible.
- 2026-07-08：访问判定 presenter helper 现在首选 `accessDecisionRecordTone`，同时保留旧 tone helper 别名兼容。
- 2026-07-08: Access-query view props now use `recordRows` and `AskDecisionRecordRow` as the primary decision-record names, with older pure-function aliases kept compatible.
- 2026-07-08：访问查询视图 prop 现在以 `recordRows` 和 `AskDecisionRecordRow` 作为判定记录主名称，同时保留旧纯函数别名兼容。
- 2026-07-08: Access-query decision records now use `accessDecisionRecordMessageLabel` and `ask.recordMessage.*`.
- 2026-07-08：访问查询判定记录现在使用 `accessDecisionRecordMessageLabel` 与 `ask.recordMessage.*`。
- 2026-07-08: Access-query decision rows now emit `ask.recordLayer.*` translation keys.
- 2026-07-08：访问查询判定行现在输出 `ask.recordLayer.*` 翻译 key。
- 2026-07-08: Access-query presentation now prefers `decisionRecordRows` naming for decision records while keeping the older chain-row helper compatible.
- 2026-07-08：访问查询展示现在首选 `decisionRecordRows` 判定记录命名，同时保留旧链路行 helper 兼容。
- 2026-07-08: The public frontend design reference now uses audit-record wording and is covered by the public product-doc wording guard.
- 2026-07-08：公开前端设计参考现在使用审计记录表述，并纳入公开产品文档用词守护。
- 2026-07-08: The console controller now uses acceptance-history local naming for go-live history while preserving the existing backend `evidenceRuns` data contract.
- 2026-07-08：控制台控制器现在用验收历史作为上线历史的本地命名，同时保留后端已有 `evidenceRuns` 数据合同。
- 2026-07-08: Permission workbench preview, production readiness, and acceptance report responses now return `export_acceptance_report` as the preferred report-export `nextActionCode`.
- 2026-07-08：权限变更工作台预览、状态检查和验收报告响应现在返回 `export_acceptance_report` 作为报告导出的首选 `nextActionCode`。
- 2026-07-08: Permission workbench action handling now prefers `export_acceptance_report` while retaining `export_production_evidence` as a legacy backend compatibility alias.
- 2026-07-08：权限变更工作台的 action 处理现在首选 `export_acceptance_report`，同时保留 `export_production_evidence` 作为旧后端兼容别名。
- 2026-07-08: The permission package approval scenario now prints acceptance report wording instead of production-report wording for operator-facing status and error output.
- 2026-07-08：权限包审批场景现在在面向操作者的状态与错误输出中使用验收报告表述，不再使用 production-report 旧表述。
- 2026-07-08: Frontend API helpers now expose `permissionPackageAcceptanceReportPath` and `fetchPermissionPackageAcceptanceReport` as the primary report names while retaining older aliases.
- 2026-07-08：前端 API helper 现在以 `permissionPackageAcceptanceReportPath` 和 `fetchPermissionPackageAcceptanceReport` 作为报告主名称，同时保留旧别名。
- 2026-07-08: The permission console now calls the preferred acceptance report fetch helper while keeping older report fetch aliases compatible.
- 2026-07-08：权限控制台现在调用首选验收报告 fetch helper，同时保留旧报告 fetch 别名兼容。
- 2026-07-08: Go-live acceptance report state and component props now use `acceptanceReport` naming while keeping the report API helper compatible.
- 2026-07-08：上线验收报告 state 与组件 prop 现在使用 `acceptanceReport` 命名，同时保留报告 API helper 兼容。
- 2026-07-08: Frontend report models now expose `PermissionPackageAcceptanceReport` as the preferred type while keeping older report type and fetch aliases compatible.
- 2026-07-08：前端报告模型现在提供首选 `PermissionPackageAcceptanceReport` 类型，同时保留旧报告类型和 fetch 别名兼容。
- 2026-07-08: Acceptance report export state now uses preferred frontend handler and prop names while preserving backend report compatibility contracts.
- 2026-07-08：验收报告导出状态现在使用首选前端 handler 与 prop 命名，同时保留后端报告兼容契约。
- 2026-07-08: Go-live report actions now use preferred acceptance-report translation and message keys while preserving older report aliases for compatibility.
- 2026-07-08：上线报告操作现在使用首选的 acceptance-report 翻译与消息 key，同时保留旧报告别名兼容。
- 2026-07-08: Permission-change concept guidance and trace panels now use preferred acceptance-materials and trace-record translation keys while keeping old keys compatible.
- 2026-07-08：权限变更概念说明和追踪面板现在使用首选的验收材料与追踪记录翻译 key，同时保留旧 key 兼容。
- 2026-07-08: Runtime record metrics now use preferred `runtimeRecord` helper and `metric.runtimeRecords` translation names while keeping old aliases compatible.
- 2026-07-08：运行记录指标现在使用首选的 `runtimeRecord` helper 和 `metric.runtimeRecords` 翻译命名，同时保留旧别名兼容。
- 2026-07-08: Runtime record UI components now live under `RuntimeRecordViews`, matching the current go-live and audit wording while preserving backend field compatibility.
- 2026-07-08：运行记录 UI 组件现在归入 `RuntimeRecordViews`，与当前上线和审计用词一致，同时保持后端字段兼容。
- 2026-07-08: The getting-started status step now uses preferred `confirm-status` and `chain.status` keys without older setup-step keys.
- 2026-07-08：首次使用流程的上线状态步骤现在使用首选 `confirm-status` 和 `chain.status` key，不再依赖旧接入步骤 key。
- 2026-07-08: The go-live acceptance history panel now uses preferred acceptance-history component, prop, and translation keys while keeping old keys compatible.
- 2026-07-08：上线验收历史面板现在使用首选的 acceptance-history 组件、属性和翻译 key，同时保留旧 key 兼容。
- 2026-07-08: The go-live status page container is now named `GoLiveStatusView` in the frontend, matching the preferred route and translation naming.
- 2026-07-08：前端上线状态页容器现在命名为 `GoLiveStatusView`，与首选路由和翻译命名保持一致。
- 2026-07-08: The go-live status workspace now has preferred `go-live` translation keys, so localized sidebar and page titles do not fall back to old go-live status keys.
- 2026-07-08：上线状态页现在具备首选 `go-live` 翻译 key，侧栏和页面标题不会再依赖旧上线状态 key 回退。
- 2026-07-08: The web console now uses `go-live` as the preferred internal navigation key for the go-live status workspace while keeping old `evidence` hashes compatible.
- 2026-07-08：Web 控制台现在使用 `go-live` 作为上线状态页的首选内部导航 key，同时继续兼容旧 `evidence` hash。
- 2026-07-08: Frontend API helpers now expose preferred production-report names while keeping the previous report helper aliases for compatibility.
- 2026-07-08：前端 API helper 现在提供首选的上线状态报告命名，同时保留旧 helper 别名以兼容现有调用。
- 2026-07-08: README and product journey docs now keep legacy Management MCP report-export aliases out of the primary path and link to a dedicated engineering compatibility map.
- 2026-07-08：README 和产品旅程现在不在主路径展示旧版 Management MCP 报告导出别名，兼容映射集中到工程说明。
- 2026-07-08: Production report engineering docs now use report/record wording and are covered by the public product-doc language regression.
- 2026-07-08：生产报告工程文档现在统一使用报告/记录措辞，并纳入公开产品文档语言回归测试。
- 2026-07-08: Public validation docs and scenario operator output now use record/report wording instead of investigation-style wording.
- 2026-07-08：公开验收文档和场景脚本输出现在统一使用记录/报告措辞，不再使用取证式措辞。
- 2026-07-08: Downloaded go-live status report filenames now include a short report digest for easier handoff matching.
- 2026-07-08：下载的上线状态报告文件名现在会包含短报告摘要，便于交接时匹配。
- 2026-07-08: The go-live status report digest in the console can now be copied as the full value while the primary UI keeps the shortened display.
- 2026-07-08：控制台里的上线状态报告摘要现在可以复制完整值，同时主界面仍保持短摘要显示。
- 2026-07-08: The go-live status workspace now shows the exported report digest next to the authenticated exporter for handoff verification.
- 2026-07-08：上线状态页现在会在认证导出人旁显示已导出报告摘要，便于交接复核。
- 2026-07-08: Export success messaging now names the authenticated admin who generated the go-live status report.
- 2026-07-08：上线状态报告导出成功提示现在会显示生成报告的认证管理员。
- 2026-07-08: The go-live check UI now shows the matching exported report's authenticated exporter and export time after a report download.
- 2026-07-08：上线检查界面现在会在导出报告后显示匹配报告的认证导出人和导出时间。
- 2026-07-08: Backend coverage now verifies that production go-live status reports stamp named authenticated admin exporters in addition to the local development actor.
- 2026-07-08：后端测试现在会校验上线状态报告能记录命名认证管理员导出人，并覆盖本地开发 actor。
- 2026-07-08: Production go-live status reports now include `generatedBy`, so handoff reviewers can see which authenticated admin exported the report.
- 2026-07-08：上线状态报告现在会包含 `generatedBy`，交接复核方可以看到是哪一个已认证管理员导出了报告。
- 2026-07-08: Production go-live status reports now include `reportDigestAlgorithm`, making the `reportDigest` verification contract self-describing for handoff reviewers.
- 2026-07-08：上线状态报告现在会包含 `reportDigestAlgorithm`，让交接复核方可以直接知道 `reportDigest` 的校验合同。
- 2026-07-08: Production go-live status reports now include a stable `reportDigest` over the report JSON payload, and the release scenario recalculates it before accepting the report.
- 2026-07-08：上线状态报告现在会包含基于报告 JSON 内容生成的稳定 `reportDigest`，发布场景会重新计算后再接受该报告。
- 2026-07-08: Production go-live status reports now include a `platformContract` stamp with the API version plus Management MCP catalog `metadataVersion` and `catalogDigest`, and the release scenario cross-checks it against `/api/v1/system/info`.
- 2026-07-08：上线状态报告现在会包含 `platformContract` 合同戳，记录 API 版本以及 Management MCP 目录的 `metadataVersion` 和 `catalogDigest`；发布场景会将其与 `/api/v1/system/info` 交叉校验。
- `/api/v1/system/info` and Management MCP `tools/list` now expose the same stable `catalogDigest`, letting admin agents and release scenarios detect catalog drift even when summary counts still match.
- `/api/v1/system/info` 和 Management MCP `tools/list` 现在会暴露同一个稳定 `catalogDigest`，让管理 Agent 和发布场景在摘要计数相同但目录内容漂移时也能发现问题。
- `/api/v1/system/info` now includes Management MCP tool-catalog summary counts for total tools, confirmation-required write tools, and write tools with confirmation input schemas, and the release scenario cross-checks the summary against live `tools/list`.
- `/api/v1/system/info` 现在会返回 Management MCP 工具目录摘要计数，包括工具总数、需要确认的写工具数和已暴露确认 input schema 的写工具数；发布场景会将摘要与真实 `tools/list` 交叉校验。
- Management MCP tool-catalog metadata is now version `4`, and `/api/v1/system/info` advertises `management_mcp_tools_metadata_v4` to mark the confirmation-schema contract for write tools.
- Management MCP 工具目录元数据现在升级为 `4`，`/api/v1/system/info` 会声明 `management_mcp_tools_metadata_v4`，用于标记写工具确认参数 schema 契约。
- The permission-package approval release scenario now verifies that live Management MCP write tools expose the required confirmation input schema in `tools/list`.
- 权限包审批发布场景现在会校验真实 Management MCP 写工具是否在 `tools/list` 中暴露必需的确认 input schema。
- Connection diagnostics now blocks Management MCP catalogs where confirmation-required write tools do not expose the required `confirmation.confirmed` and `confirmation.reason` input schema.
- 连接诊断现在会阻断缺少写操作确认 input schema 的 Management MCP 工具目录；需要确认的写工具必须声明 `confirmation.confirmed` 和 `confirmation.reason`。
- Management MCP `tools/list` input schemas now include the required `confirmation.confirmed` and `confirmation.reason` object for every confirmation-required write tool, so admin agents can build valid write calls directly from the catalog contract.
- Management MCP 的 `tools/list` 现在会在所有需要确认的写工具 input schema 中声明必填的 `confirmation.confirmed` 和 `confirmation.reason`，让管理 Agent 可直接按目录契约构造合法写调用。
- Management MCP confirmation audit reasons now redact common bearer tokens, API tokens, admin keys, passwords, and secret key patterns before they are stored in mutation audit metadata.
- Management MCP 写确认说明写入审计前现在会脱敏常见 Bearer token、API token、管理员 key、密码和 secret key 形态，避免误把凭据落入变更审计 metadata。
- Management MCP confirmed write calls now stamp the existing mutation audit event with the invoked tool name and trimmed confirmation reason, giving operators a durable handoff trail without adding duplicate audit rows.
- Management MCP 已确认的写调用现在会把被调用工具名和裁剪后的确认说明写入原有变更审计事件，为管理员保留可追溯的交接记录，同时避免重复审计行。
- Management MCP write confirmations now cap `confirmation.reason` at 500 characters, rejecting oversized operator handoff text before write tools mutate state.
- Management MCP 写操作确认现在会将 `confirmation.reason` 限制在 500 个字符以内，超长操作确认说明会在写工具修改状态前被拒绝。
- Management MCP write confirmation now fails closed from tool safety metadata, so mutating tools still require confirmation if future execution metadata is incomplete.
- Management MCP 写操作确认现在会基于工具安全元数据兜底；如果未来工具的 execution 元数据漏配，只要安全元数据标记为写入状态，仍会要求确认。
- Management MCP write tools that advertise `execution.confirmationRequired` now reject tool calls unless arguments include `confirmation.confirmed=true` and a non-empty `confirmation.reason`.
- 标记了 `execution.confirmationRequired` 的 Management MCP 写工具现在会在服务端强制校验确认信息；调用参数必须包含 `confirmation.confirmed=true` 和非空 `confirmation.reason`。
- Management MCP `tools/list` now returns `execution` metadata for every tool, including idempotency, confirmation, preflight, audit-resource, and one-time-secret hints for admin-agent callers.
- Management MCP 的 `tools/list` 现在会为每个工具返回 `execution` 元数据，包括幂等性、确认要求、前置预检、审计资源和一次性密钥提示，便于管理 Agent 安全调用。
- Management MCP `tools/list` now returns `lifecycle` metadata for every tool, including machine-readable compatibility-alias status and preferred tool names for legacy aliases.
- Management MCP 的 `tools/list` 现在会为每个工具返回 `lifecycle` 元数据，包括兼容别名状态和旧别名对应的首选工具名，便于管理 Agent 直接读取。
- Management MCP now exposes `export_permission_package_production_report` as the preferred read-only acceptance-report export tool while retaining a documented compatibility alias for old clients.
- Management MCP 现在提供 `export_permission_package_production_report` 作为首选的只读验收报告导出工具，同时继续保留面向旧客户端的兼容别名。
- Connection diagnostics now requires the preferred `export_permission_package_production_report` tool in the Management MCP catalog, so old APIs that only expose the legacy alias are blocked before admin-agent automation runs.
- 连接诊断现在要求 Management MCP 工具目录包含首选的 `export_permission_package_production_report` 工具；如果旧 API 只暴露兼容别名，会在管理 Agent 自动执行前被阻断。
- Connection diagnostics now checks that the Management MCP catalog exposes every current non-legacy management tool, including administrator identity lifecycle tools, before allowing admin-agent automation.
- 连接诊断现在会检查 Management MCP 工具目录是否暴露当前所有非兼容别名的管理工具，包括管理员身份生命周期工具，再允许管理 Agent 自动执行。
- Frontend API compatibility labels now use one shared coverage-checked map, so every required console capability must have an English and Simplified Chinese operator label before it can appear in diagnostics.
- 前端 API 兼容能力标签现在使用一份带覆盖测试的共享映射，确保每个控制台必需能力在进入诊断前都具备英文和简体中文的操作员可读标签。
- Unknown API compatibility contract failures now fall back to a localized upgrade prompt instead of echoing raw `system info contract issues` messages into diagnostics or preflight panels.
- 未知 API 兼容契约失败现在会回退为本地化升级提示，不再把原始 `system info contract issues` 信息回显到诊断或预检面板。
- API compatibility failures now render missing console capabilities as localized operator-readable module names instead of raw `permission_package_*` or Management MCP capability keys.
- API 兼容失败现在会把缺失控制台能力展示为本地化的模块名称，不再向管理员暴露原始 `permission_package_*` 或 Management MCP 能力键。
- API compatibility failures caused only by Management MCP catalog metadata mismatches now use a dedicated localized operator message instead of exposing raw contract field names in diagnostics or preflight panels.
- 仅由 Management MCP 目录元数据不兼容导致的 API 兼容失败，现在会展示专门的本地化管理员提示，不再在诊断或预检面板中暴露原始契约字段名。
- The web console now validates the `managementMcpToolCatalog` system-info summary during API compatibility checks, blocking admin-agent workflows when a backend misstates or omits the Management MCP catalog metadata contract.
- Web 控制台现在会在 API 兼容检查中验证 `managementMcpToolCatalog` 系统信息摘要；当后端误声明或缺失 Management MCP 目录元数据契约时，会阻断管理 Agent 工作流。
- `GET /api/v1/system/info` now includes a `managementMcpToolCatalog` contract summary with metadata version and required metadata fields, giving admin agents a public compatibility hint without exposing live management tools.
- `GET /api/v1/system/info` 现在包含 `managementMcpToolCatalog` 契约摘要，声明元数据版本和必需元数据字段，让管理 Agent 可在不暴露实时管理工具的前提下进行公开兼容判断。
- `GET /api/v1/system/info` now advertises `management_mcp_tools_metadata_v4`, and the web console requires it during API compatibility checks before running Management MCP catalog diagnostics.
- `GET /api/v1/system/info` 现在会声明 `management_mcp_tools_metadata_v4`，Web 控制台会在运行 Management MCP 工具目录诊断前先把它纳入 API 兼容检查。
- Connection diagnostics now checks the Management MCP `tools/list` catalog contract, including `metadataVersion`, `safety`, `access`, `lifecycle`, `execution`, and write-tool confirmation schemas, so operators can catch incompatible admin-agent tooling before automated writes.
- 连接诊断现在会检查 Management MCP 的 `tools/list` 目录契约，包括 `metadataVersion`、`safety`、`access`、`lifecycle`、`execution` 和写工具确认参数 schema，让管理员在自动写操作前发现管理 Agent 工具兼容问题。
- Management MCP `tools/list` now returns top-level `metadataVersion: 4`, giving admin-agent clients a stable contract marker for the current `safety`, `access`, `lifecycle`, `execution`, and write-tool confirmation schema metadata.
- Management MCP 的 `tools/list` 现在会返回顶层 `metadataVersion: 4`，为管理 Agent 客户端标记当前 `safety`、`access`、`lifecycle`、`execution` 和写工具确认参数 schema 元数据契约。
- Management MCP `tools/list` now returns `access` metadata for every admin tool, including required role, scope boundary, and reviewer binding, so admin agents can route calls without parsing descriptions.
- Management MCP 的 `tools/list` 现在会为每个管理工具返回 `access` 元数据，包括所需角色、范围边界和审批人绑定，让管理 Agent 无需解析描述文案也能判断调用边界。
- Management MCP `tools/list` now returns `safety` metadata for every admin tool, including operation type, read-only status, mutation status, and approval mode, so admin agents can avoid accidental writes.
- Management MCP 的 `tools/list` 现在会为每个管理工具返回 `safety` 元数据，包括操作类型、只读状态、是否写入状态和审批模式，让管理 Agent 避免误触发写操作。
- Management MCP `explain_access_decision` now returns stable `nextActionCodes` for denied and allowed access explanations, so admin agents can repair missing grant layers without parsing English `nextActions`.
- Management MCP 的 `explain_access_decision` 现在会为拒绝和允许的访问解释返回稳定的 `nextActionCodes`，让管理 Agent 无需解析英文 `nextActions` 也能修复缺失授权层。
- Management MCP `explain_permission_package_draft` now returns top-level `nextActionCodes` for draft readiness, policy-gate approval, blocked simulation rows, and direct apply guidance, so admin agents can follow structured actions without parsing prose.
- Management MCP 的 `explain_permission_package_draft` 现在会返回顶层 `nextActionCodes`，覆盖草案就绪、策略门禁审批、阻断模拟行和直接应用提示，让管理 Agent 无需解析自然语言也能执行结构化下一步。
- The web console now renders permission-package policy-gate follow-up guidance from stable `nextActionCodes` first, keeping approval-required prompts localized and free of backend prose fallbacks.
- Web 控制台现在会优先用稳定的 `nextActionCodes` 渲染权限包策略门禁的下一步提示，让需审批提示保持本地化，并避免回退展示后端自然语言。
- Permission-package policy gates now include stable `nextActionCodes` for approval-required drafts, so admin agents and fallback console logic can route approval setup without parsing English `nextActions`.
- 权限包策略门禁现在会为需审批草案返回稳定的 `nextActionCodes`，让管理 Agent 和控制台兜底逻辑无需解析英文 `nextActions` 也能进入审批配置。
- Permission-package apply preflight responses now include stable `nextActionCodes` alongside legacy `nextActions`, and the web console renders preflight follow-up guidance from codes first while preserving fallback compatibility.
- 权限包应用前预检现在会在旧版 `nextActions` 之外返回稳定的 `nextActionCodes`；Web 控制台会优先按代码渲染预检下一步，同时保留旧响应兼容。
- Release readiness now includes `make scenario-permission-package-approval` and `make ai-admin-browser-journey`, proving the v0.2.0 approval-required permission package journey in `make release-check` across API, MCP, CORS, and live web-console serving.
- 发布验收现在包含 `make scenario-permission-package-approval` 和 `make ai-admin-browser-journey`，在 `make release-check` 中覆盖 API、MCP、CORS 和 Web 控制台运行时的 v0.2.0 需审批权限包主旅程。
- Production deployment preflight now runs before PostgreSQL storage initialization, so invalid production configuration fails before migrations, credential-key parsing, or database connection attempts.
- 生产部署预检现在会先于 PostgreSQL 存储初始化执行，因此无效生产配置会在迁移、凭据密钥解析或数据库连接尝试之前失败。
- `AGENT_HARBOR_CORS_ORIGINS` now rejects wildcard, path-bearing, non-HTTP, or otherwise invalid browser origins, and production preflight reports invalid CORS origin configuration as a blocking startup error.
- `AGENT_HARBOR_CORS_ORIGINS` 现在会拒绝通配、带路径、非 HTTP 或其他无效浏览器 Origin；生产预检会把无效 CORS 来源配置作为启动阻断错误。
- Web-console session cookies now set `Secure` for direct TLS requests or trusted local/private proxy requests carrying `X-Forwarded-Proto: https` or `Forwarded: proto=https`, while ignoring spoofed forwarded scheme headers from public clients.
- Web 控制台会话 Cookie 现在会在真实 TLS 请求，或可信本机/私网代理携带 `X-Forwarded-Proto: https` 或 `Forwarded: proto=https` 时设置 `Secure`，同时忽略公网客户端伪造的转发协议信息。
- PostgreSQL credential encryption keys now reject repeated, low-diversity, and common sample values instead of accepting any 32-byte string.
- PostgreSQL 凭据加密密钥现在会拒绝重复、低多样性和常见示例值，不再接受任意 32 字节字符串。
- Production deployment mode now requires `AGENT_HARBOR_SESSION_SECRET` and blocks missing, short, or common weak values before startup.
- 生产部署模式现在要求配置 `AGENT_HARBOR_SESSION_SECRET`，并会在启动前阻断缺失、过短或常见弱值。
- Production deployment mode now blocks short or common weak bootstrap admin keys configured through `AGENT_HARBOR_ADMIN_KEY` or `AGENT_HARBOR_ADMIN_IDENTITIES`.
- 生产部署模式现在会阻断通过 `AGENT_HARBOR_ADMIN_KEY` 或 `AGENT_HARBOR_ADMIN_IDENTITIES` 配置的过短或常见弱值引导管理员密钥。
- Production deployment mode now blocks `AGENT_HARBOR_ADMIN_KEY` when it matches any `AGENT_HARBOR_ADMIN_IDENTITIES` key, preventing ambiguous bootstrap administrator identity resolution.
- 生产部署模式现在会阻断 `AGENT_HARBOR_ADMIN_KEY` 与任一 `AGENT_HARBOR_ADMIN_IDENTITIES` key 相同的配置，避免引导管理员身份解析产生歧义。
- Production deployment mode now validates the full `AGENT_HARBOR_ADMIN_IDENTITIES` syntax before storage initialization, blocking malformed actors, scoped attributes, duplicate identities, unknown roles, or missing scoped tenants before the admin path can start with broken boundaries.
- 生产部署模式现在会在存储初始化前完整校验 `AGENT_HARBOR_ADMIN_IDENTITIES` 语法，阻断格式错误的 actor、范围属性、重复身份、未知角色或缺失范围租户，避免管理链路带着错误边界启动。
- Production deployment mode now requires a bootstrap platform administrator through `AGENT_HARBOR_ADMIN_KEY` or a `role=platform_admin` named identity, preventing tenant-only admin configs from starting without a recovery administration path.
- 生产部署模式现在要求通过 `AGENT_HARBOR_ADMIN_KEY` 或 `role=platform_admin` 具名身份保留引导平台管理员，避免只有租户管理员的配置在缺少恢复管理入口时启动。
- Production deployment mode now rejects `role=platform_admin` named identities that also include tenant or workspace scope, preventing misleading bootstrap admin boundaries.
- 生产部署模式现在会拒绝同时包含租户或工作区范围的 `role=platform_admin` 具名身份，避免引导管理员边界表达与实际平台权限不一致。
- Production deployment mode now rejects `AGENT_HARBOR_ADMIN_IDENTITIES` actors named `admin-key` or `local-dev`, keeping built-in bootstrap/development principals distinct from named administrator identities.
- 生产部署模式现在会拒绝在 `AGENT_HARBOR_ADMIN_IDENTITIES` 中使用 `admin-key` 或 `local-dev` 作为 actor，确保内置引导/开发主体与具名管理员身份保持区分。
- Bootstrap and managed administrator actors now require stable machine-readable names using 1-80 letters, numbers, dots, underscores, hyphens, or at signs, preventing unsafe identity names from reaching audit, approval routing, or operator sessions.
- 引导管理员和托管管理员的 actor 现在必须使用 1-80 位字母、数字、点、下划线、连字符或 at 符号，避免不安全身份名称进入审计、审批路由或操作人会话。
- Managed administrator key rotation now invalidates browser sessions issued before the rotation, closing stale console sessions after key containment.
- 托管管理员密钥轮换现在会让轮换前签发的浏览器会话失效，在密钥止损后同步关闭旧控制台会话。
- Managed administrator browser sessions now preserve subsecond issue precision, so a session created immediately after key rotation is not rejected as stale; legacy second-precision session tokens remain accepted.
- 托管管理员浏览器会话现在会保留亚秒级签发精度，因此密钥轮换后立即创建的新会话不会被误判为旧会话；旧的秒级精度会话 token 仍保持兼容。
- Managed administrator disablement now has explicit lifecycle coverage for invalidating existing browser sessions, making disablement a verified containment action.
- 托管管理员禁用现在明确覆盖已有浏览器会话失效路径，使禁用动作成为可验证的即时止损手段。
- Managed administrator key rotation now rejects disabled identities with a stable conflict instead of returning a one-time key that cannot authenticate.
- 托管管理员密钥轮换现在会对已禁用身份返回稳定冲突错误，不再返回无法登录的一次性密钥。
- Managed administrator disablement now rejects already-disabled identities with a stable conflict instead of recording duplicate lifecycle audit events.
- 托管管理员禁用现在会对已禁用身份返回稳定冲突错误，不再记录重复的生命周期审计事件。
- Management MCP tool errors now include structured application error data, so admin agents can distinguish lifecycle conflicts such as disabled administrator identities from retryable failures.
- Management MCP 工具错误现在包含结构化业务错误数据，便于管理 Agent 区分已禁用管理员身份等生命周期冲突和可重试故障。
- Scoped administrators can no longer read out-of-scope tenant, Agent, access-profile, or access-decision metadata through direct object reads, HTTP explain, or management MCP explain paths.
- 范围化管理员现在不能再通过对象详情、HTTP 访问判定说明或 Management MCP 访问判定说明读取范围外租户、Agent、访问画像或访问判定元数据。
- Scoped administrators can no longer attach out-of-scope tenant entitlements or workspace assignments through direct assignment creation.
- 范围化管理员现在不能再通过直接创建分配，把范围外的租户授权或工作区分配接入当前工作区。
- Scoped administrator access-grant lists now only return grants whose caller and target are both inside the authenticated management scope.
- 范围化管理员的访问授权列表现在只返回调用方和目标都位于认证管理范围内的授权关系。
- Legacy or imported access grants no longer authorize data-plane calls when caller and target agents are outside the same tenant workspace.
- 历史导入或直接写入的访问授权现在不能再放行调用方和目标 Agent 不在同一租户工作区的数据面调用。
- Scoped administrators can no longer revoke or infer access-grant records whose caller and target are not both inside their authenticated management scope.
- 范围化管理员现在不能再撤销或推断调用方与目标并未同时位于其认证管理范围内的访问授权记录。
- Scoped route-policy reads and mutations now hide dirty policies whose stored caller or target no longer belongs to the policy's management workspace.
- 范围化路由策略读取和变更现在会隐藏调用方或目标已不属于策略管理工作区的脏策略记录。
- Scoped runtime trace lists now require route traces to keep caller and target agents inside scope, while tenant-governed capability traces must either resolve direct target/capability records inside the scoped runtime workspace or match a scoped entitlement, workspace assignment, and caller assignment chain.
- 范围化运行追踪列表现在要求路由追踪的调用方和目标 Agent 同时位于范围内；租户治理下的能力追踪必须满足两者之一：直接目标/能力记录位于当前运行记录的范围化工作区内，或匹配当前范围内的租户授权、工作区分配和调用实例分配链。
- Scoped permission-package application reads now hide dirty applications whose caller or target no longer belongs to the current management workspace, and redact out-of-scope capability IDs and keys from REST, management MCP, production readiness, and production report responses.
- 范围化权限包应用读取现在会隐藏调用方或目标已不属于当前管理工作区的脏应用记录，并在 REST、Management MCP、状态检查和上线报告响应中脱敏范围外能力 ID 与能力键。
- Scoped permission-package applied audit metadata is now rebuilt from the visible application record before REST, production readiness, or management MCP responses are returned, preventing dirty audit metadata from leaking out-of-scope targets or capabilities.
- 范围化权限包应用审计元数据现在会在 REST、状态检查或 Management MCP 响应返回前，基于可见应用记录重新生成，避免脏审计元数据泄露范围外目标或能力。
- Scoped permission-package approval audit metadata is now rebuilt from the visible approval request before REST audit responses are returned, preventing dirty approval audit rows from leaking out-of-scope targets or capabilities.
- 范围化权限包审批审计元数据现在会在 REST 审计响应返回前，基于可见审批请求重新生成，避免脏审批审计记录泄露范围外目标或能力。
- Scoped permission-package approval request lists now hide dirty requests whose caller or target no longer belongs to the current management workspace, and redact out-of-scope capability IDs, keys, fingerprints, and policy reasons from visible requests.
- 范围化权限包审批请求列表现在会隐藏调用方或目标已不属于当前管理工作区的脏请求，并在可见请求中脱敏范围外能力 ID、能力键、指纹和策略原因。
- Scoped administrators can no longer approve, reject, or withdraw dirty permission-package approval requests whose existing caller or target agents are outside the request workspace or authenticated management scope.
- 范围化管理员现在不能再批准、拒绝或撤回调用方或目标 Agent 已经不在请求工作区或认证管理范围内的脏权限包审批请求。
- Permission-package approval resolution and withdrawal now require the referenced caller and target agents to still exist, preventing stale approval rows from moving into an approved or withdrawn state.
- 权限包审批处理和撤回现在要求引用的调用方与目标 Agent 仍然存在，避免陈旧审批记录继续进入已批准或已撤回状态。
- Expired permission-package approval requests can no longer be approved or rejected, keeping expired pending rows from moving into misleading resolved states.
- 已过期的权限包审批请求现在不能再被批准或拒绝，避免过期待处理记录进入误导性的已处理状态。
- Permission-package workbench previews now ignore expired pending or approved approval requests when selecting the current operator step, so operators are sent back to create a fresh approval instead of waiting on stale approvals.
- 权限包工作台预览现在会在选择当前操作步骤时忽略已过期的待审批或已批准审批请求，让操作人回到新建审批，而不是停留在陈旧审批上。
- Pending permission-package approval queues now filter expired requests before applying response limits, preventing stale approvals from hiding actionable pending approvals in REST and management MCP lists.
- 待处理权限包审批队列现在会先过滤已过期请求再应用返回数量限制，避免陈旧审批在 REST 和 Management MCP 列表中挤掉仍可处理的审批。
- Permission-package apply preflight now blocks same-scope permission changes that have already been applied, while production readiness treats that blocker as the expected post-apply state when a matching application record exists.
- 权限包应用前预检现在会阻断同范围、已应用过的权限变更；当存在匹配的应用记录时，状态检查会把该阻断识别为已应用后的正常状态。
- Permission-package approval responses now expose an `effectiveStatus` and `isExpired` flag for expired pending or approved requests, so REST, management MCP, and the console do not treat stale approvals as actionable.
- 权限包审批响应现在会为已过期的待审批或已批准请求返回 `effectiveStatus` 和 `isExpired`，确保 REST、Management MCP 和控制台不会把陈旧审批当作仍可处理的请求。
- Permission-package approval request creation now rejects duplicate active pending requests with stable `PERMISSION_PACKAGE_APPROVAL_ALREADY_PENDING` conflicts across REST and management MCP, while allowing a fresh request after the previous pending approval expires.
- 权限包审批请求创建现在会在 REST 和 Management MCP 中用稳定的 `PERMISSION_PACKAGE_APPROVAL_ALREADY_PENDING` 冲突错误拒绝重复的有效待审批请求，同时允许过期后重新发起新请求。
- Permission-package approval request storage now enforces the same duplicate active pending guard atomically in memory and PostgreSQL, closing concurrent REST or management MCP race windows.
- 权限包审批请求存储现在会在内存和 PostgreSQL 中原子执行同一套有效待审批防重规则，关闭 REST 或 Management MCP 并发创建时的竞争窗口。
- Permission-package approval approve, reject, and withdraw operations now use storage-level atomic pending-state transitions, preventing stale concurrent reviewers from overwriting an already resolved or consumed approval request.
- 权限包审批的批准、拒绝和撤回现在使用存储层原子待处理状态转移，避免并发下的陈旧审批操作覆盖已经处理或已消费的审批请求。
- Direct permission-package apply now rejects duplicate same-scope application retries with stable `PERMISSION_PACKAGE_ALREADY_APPLIED` conflicts, preventing repeated grant chains or audit rows after client timeouts.
- 无需审批的权限包直接应用现在会用稳定的 `PERMISSION_PACKAGE_ALREADY_APPLIED` 冲突错误拒绝同范围重复提交，避免客户端超时重试后重复创建授权链或审计记录。
- Managed administrator creation now has explicit coverage rejecting actors that reuse bootstrap administrator actors, keeping sessions, audit rows, and approval routing unambiguous.
- 托管管理员创建现在明确覆盖拒绝复用引导管理员 actor，避免会话主体、审计记录和审批路由含混。
- PostgreSQL-backed managed administrator creation now maps duplicate actor or id constraint races to stable 409 conflict errors instead of generic internal errors.
- PostgreSQL 持久化下的托管管理员创建现在会把重复 actor 或 id 的约束竞争映射为稳定的 409 冲突错误，而不是通用内部错误。
- Production deployment mode now requires `AGENT_HARBOR_DATABASE_URL`, blocking in-memory production startup before tenant, grant, credential, or audit state can be lost on restart.
- 生产部署模式现在要求配置 `AGENT_HARBOR_DATABASE_URL`，会在租户、授权、凭据或审计状态可能因重启丢失前阻断内存存储生产启动。
- Production deployment mode now validates `AGENT_HARBOR_CREDENTIAL_KEY` before PostgreSQL initialization when persistent storage is configured, blocking missing or weak credential encryption keys before database connection or migration.
- 生产部署模式现在会在配置持久化存储时先校验 `AGENT_HARBOR_CREDENTIAL_KEY`，在数据库连接或迁移前阻断缺失或弱值凭据加密密钥。
- Production deployment mode now validates `AGENT_HARBOR_DATABASE_URL` syntax before PostgreSQL initialization and reports a redacted startup error for invalid connection strings.
- 生产部署模式现在会在 PostgreSQL 初始化前校验 `AGENT_HARBOR_DATABASE_URL` 格式，并对无效连接串返回脱敏启动错误。
- Production deployment mode now validates configured `AGENT_HARBOR_APPROVAL_REVIEWERS` routing before storage initialization, blocking malformed reviewer scopes before the approval path can start with broken routing.
- 生产部署模式现在会在存储初始化前校验已配置的 `AGENT_HARBOR_APPROVAL_REVIEWERS` 审批人路由，阻断格式错误的审批范围，避免审批链路带着错误路由启动。
- Production deployment mode now requires configured approval reviewers to match a bootstrap `security_reviewer` or `platform_admin` identity, preventing approval routes that no authenticated reviewer can operate.
- 生产部署模式现在要求已配置的审批人路由匹配一个引导 `security_reviewer` 或 `platform_admin` 身份，避免审批路由上线后没有可认证审批人可以处理。
- Production deployment mode now blocks approval reviewer routes that are wider than the reviewer identity's tenant/workspace scope.
- 生产部署模式现在会阻断审批人路由范围大于审批人身份租户/工作区范围的配置。
- Approval reviewer queue filtering and management MCP approval resolution now bind any supplied `reviewer` to the authenticated administrator identity, closing reviewer impersonation on read and agent-driven approval paths.
- 审批人队列过滤和管理 MCP 审批处理现在会把传入的 `reviewer` 绑定到已认证的管理员身份，关闭读取队列和 Agent 驱动审批路径上的审批人冒充。
- Approval request list APIs now default non-platform administrators to their authenticated reviewer queue when approval routing is configured and `reviewer` is omitted, while platform administrators keep all-queue visibility.
- 配置审批人路由后，审批请求列表 API 在非平台管理员省略 `reviewer` 时会默认限定到其认证身份对应的审批队列；平台管理员仍保留全局队列可见性。
- Production deployment mode now disables default local development CORS origins; browser origins must be explicitly set through `AGENT_HARBOR_CORS_ORIGINS`.
- 生产部署模式现在会关闭默认本地开发 CORS 来源；浏览器来源必须通过 `AGENT_HARBOR_CORS_ORIGINS` 显式配置。
- Bootstrap administrator identities now reject duplicate actors or duplicate keys during startup configuration parsing, preventing ambiguous audit actors and tenant/workspace boundaries.
- 引导管理员身份现在会在启动配置解析时拒绝重复 actor 或重复 key，避免审计主体和租户/工作区边界产生歧义。
- Console login rate limiting now trusts `X-Forwarded-For` only from local or private proxy sources, preventing direct clients from bypassing failed-login throttling by spoofing forwarded IPs.
- 控制台登录限流现在只在请求来自本机或私网代理时信任 `X-Forwarded-For`，防止直连客户端通过伪造转发 IP 绕过失败登录限流。
- Resource Management permission-change handoffs no longer prefill callers or targets from another tenant/workspace when the matching resource is missing in the current scope.
- 资源管理页发起权限变更时，如果当前租户/工作区缺少匹配的调用方或目标服务，将不再用其他租户/工作区的对象自动预填。
- Resource Management now scopes the main inventory, metrics, grants, routes, and runtime counts to the active tenant and workspace, preventing cross-tenant resources from appearing ready in the current workspace.
- 资源管理页现在会把主资源列表、指标、授权、路由和运行计数限定在当前租户与工作区内，避免跨租户资源在当前工作区被误显示为就绪。
- Resource Management readiness gaps now respect the active tenant and workspace scope, so resources in another tenant no longer make the current scope look ready.
- 资源管理页的准备度缺口现在会跟随当前租户和工作区上下文计算，其他租户的资源不会再让当前范围误判为已就绪。
- Resource Management Create Agent actions launched from readiness gaps now prefill safe caller or target Agent drafts without carrying endpoint or credential secrets.
- 资源管理页从准备度缺口打开“创建 Agent”时，现在会按调用方或目标服务预填安全草稿，并且不会携带 endpoint 或凭据密钥。
- Resource Management readiness gaps for missing caller or target Agents now open the Create Agent dialog directly, keeping operators in the same workspace while completing access-query setup.
- 资源管理页在缺少调用方或目标 Agent 时，现在可从访问查询准备度缺口直接打开“创建 Agent”表单，管理员无需离开当前工作区就能补齐配置。
- Permission Changes now keeps the process sidebar gated to the current step: incomplete or unapplied changes show the same safe next action as the main workflow, and runtime validation copy waits until permissions are applied.
- 权限变更的处理流程侧栏现在会跟随当前步骤：未补全或未应用的变更只显示与主流程一致的安全下一步，运行验证说明会等权限应用后再出现。
- Permission Changes now shows “Complete configuration / 补全配置” and opens the configuration sheet when required draft fields are missing, instead of suggesting approval submission too early.
- 权限变更在草稿关键字段缺失时会显示“补全配置”并打开配置面板，不再过早提示管理员“提交审批”。
- Permission Changes now opens its draft editor from an explicit command sheet, keeping the main workspace focused on current status, approval, apply, and go-live checks.
- 权限变更页现在通过明确的配置面板打开草稿编辑，主工作区默认聚焦当前状态、审批、应用和上线检查。
- Added a tenant permission center projection and console summary for tenant-scoped administrators, permissions, capabilities, data scopes, and next actions.
- Tenant permission center now shows assigned capabilities and data scopes directly in the tenant workspace, and scoped tenant-admin responses return stable empty arrays so the console does not blank on read-only administrator boundaries.
- 租户权限中心现在会在租户工作区直接展示已分配能力和数据范围；范围化租户管理员响应会返回稳定空数组，避免只读管理员边界下控制台白屏。
- Web console now includes Administrators & Boundaries, where platform administrators can create scoped managed administrators, rotate one-time keys, disable identities, and audit lifecycle changes without editing deployment configuration.
- 控制台新增“管理员与边界”，平台管理员可以在产品内创建范围化管理员、轮换一次性密钥、禁用身份并审计生命周期变更，不再依赖修改部署配置完成日常管理。
- Administrators & Boundaries now separates successful administrator writes from follow-up list reload failures, keeping one-time keys visible and avoiding false failure feedback after create, rotate, or disable operations.
- “管理员与边界”现在会区分管理员写入成功和后续列表刷新失败；创建、轮换或停用操作完成后会保留一次性密钥展示，避免把刷新失败误报成操作失败。
- Release readiness now includes `make scenario-admin-access-management`, proving managed administrator creation, scoped login, tenant-boundary enforcement, key rotation, disablement, and audit redaction in one production lifecycle gate.
- 发布验收现在包含 `make scenario-admin-access-management`，在同一个生产生命周期门禁中验证托管管理员创建、范围化登录、租户边界约束、密钥轮换、禁用和审计脱敏。
- Admin identities can now be scoped by role, tenant, and workspace. Scoped tenant admins are intersected with their allowed tenant subtree and workspace across REST management APIs, permission-package operations, browser sessions, and management MCP tools.
- 管理员身份现在可以按角色、租户和工作区设定边界；范围化租户管理员在 REST 管理 API、权限包操作、浏览器会话和管理 MCP 工具中都会被限制在授权租户子树与工作区内。
- Release readiness now includes `make scenario-admin-tenant-boundary`, proving scoped admins can list and write only in their own tenant/workspace and cannot widen access through management MCP arguments.
- 发布验收现在包含 `make scenario-admin-tenant-boundary`，用于验证范围化管理员只能在自己的租户/工作区内查看和变更，并且不能通过管理 MCP 参数扩大访问范围。
- The API now exposes public `GET /api/v1/system/info` compatibility metadata, and the console blocks permission validation early when the connected backend is missing required journey capabilities.
- API 现在公开提供 `GET /api/v1/system/info` 兼容信息；当连接的后端缺少主旅程能力时，控制台会在权限验证前明确阻断并提示升级。
- The global Connection menu now includes a production diagnostics action that checks console session, API compatibility, live data source, and MCP tool-service readiness before operators continue the permission journey.
- 全局连接菜单现在提供生产诊断操作，可在继续权限旅程前检查控制台会话、API 兼容性、实时数据源和 MCP 工具服务可用性。
- The web console production journey smoke gate now verifies the connection diagnostics source contract and system-info auth metadata against the running local stack.
- Web 控制台生产旅程 smoke gate 现在会在运行中的本地栈上验证连接诊断源码合约和系统信息认证元数据。
- The Go-Live Check workspace now uses a dedicated production acceptance model to show one ready/blocked decision, blocking items, connection status, runtime validation, and handoff readiness before supporting history tables.
- 上线检查工作区现在使用独立的上线判断模型，在历史记录表之前先展示一个可上线/已阻断判断、阻断项、连接状态、运行验证和交接状态。
- Permission Changes now returns a stable consumed-approval error code and the console shows recovery guidance with a best-effort status refresh when an already-used approval is retried.
- 权限变更现在会在重复使用已消费审批时返回稳定错误码，控制台会展示恢复指引并尽力刷新当前状态，避免管理员误以为需要重复提交。
- Permission Changes now separates successful permission application from follow-up console/profile refresh failures, keeping returned application and grant records visible instead of reporting the apply as failed.
- 权限变更现在会区分权限应用成功和后续控制台/访问画像刷新失败；应用返回的记录和授权对象会先保留在界面中，避免把刷新失败误报成应用失败。
- Production deployment mode now runs a configuration preflight that blocks development-only admin bypass and private-upstream flags before startup.
- 生产部署模式现在会执行配置预检，在启动前阻断开发专用的管理绕过和私有上游开关。
- Frontend dependency security now pins Vite's transitive `esbuild` resolution to the patched `0.28.1` line through a pnpm override, with tests guarding against lockfile downgrade.
- 前端依赖安全现在通过 pnpm override 将 Vite 传递依赖 `esbuild` 固定到已修复的 `0.28.1` 版本，并用测试防止 lockfile 回退。
- Release readiness now includes `make web-console-production-journey`, a dependency-free smoke gate for the served production journey console path.
- 发布验收现在包含 `make web-console-production-journey`，用于对已启动的生产旅程控制台路径执行无新增依赖的 smoke gate。
- Web console now shows a compact production journey checkpoint across setup, resource management, access query, permission changes, and go-live status, so operators can see the current stage and next safe action without reading technical identifiers.
- Web 控制台现在在开始使用、资源管理、访问查询、权限变更和上线状态中展示轻量生产旅程提示，管理员无需阅读技术标识即可确认当前阶段和下一步安全动作。
- First-run and AI Admin runtime validation now commit the completed runtime result before refreshing console/profile/audit records, so a late refresh failure no longer misreports a completed validation as failed.
- 首次使用和 AI Admin 运行验证现在会先记录已完成的运行结果，再刷新控制台、访问画像和审计记录；后续刷新失败不会再把已完成的验证误报为失败。
- User-facing console copy now uses acceptance records, runtime records, audit records, handoff material, and go-live status language in primary labels.
- 控制台用户可见文案现在统一使用验收记录、运行记录、审计记录、交接材料和上线状态等业务语言。
- Go-Live Check now sanitizes unknown backend next-action fallback text, so legacy wording cannot leak back into the visible production status message.
- 上线检查现在会归一未知后端下一步提示的兜底文案，避免旧版表达重新出现在可见生产状态提示中。
- Access Query now renders backend decision summaries, chain messages, and recommended next actions through localized production copy instead of showing raw English API guidance in the primary answer.
- 访问查询现在会把后端判定摘要、链路说明和建议下一步转换为本地化生产文案，不再在主答案路径直接展示英文 API 提示。
- Permission Changes now localizes unknown status-check, apply-preflight, policy, and readiness fallback guidance instead of displaying raw backend strings in the primary operator path.
- 权限变更现在会把未知的状态检查、应用前预检、策略门禁和就绪告警统一转换为本地化复核提示，不再在主操作路径直接展示后端原始文案。
- Permission Changes presenter logic now owns readiness/preflight copy fallbacks, and obsolete duplicated presentation helpers were removed from `ConsoleController`.
- 权限变更的展示层现在统一承接就绪/预检文案兜底，并从 `ConsoleController` 删除了过期的重复展示辅助函数。
- Console operator messages now store translation descriptors instead of rendered language snapshots across Access Query, Tenant Access Profile, Capability Governance, Core Journey, and Resource Management.
- 控制台操作反馈现在在访问查询、租户访问画像、能力治理、核心自检和资源管理中存储翻译描述符，而不是已渲染的语言快照。
- AI Admin inline status messages for readiness, preflight, reviewer queue, access answers, application health, impact, production status, and validation journey now re-render from the active language.
- AI Admin 的就绪检查、应用前预检、审批队列、访问判定、应用健康、影响分析、上线状态和运行验证等内联状态消息现在会按当前语言重新渲染。
- Browser console fallbacks now avoid echoing raw backend error text in administrator and management operation messages on the primary operator path.
- 浏览器控制台现在会避免在管理员与资源管理操作提示中直接回显后端原始错误文本，降低中文主路径出现英文接口错误的风险。
- Resource Management now presents lifecycle operations directly in the resource workbench: create Agent, create key, rotate credential, create policy, review capabilities, start permission changes, and review runtime all start from the same entry.
- 资源管理页现在把生命周期操作直接收束到资源工作台：创建 Agent、创建密钥、轮换凭据、创建策略、查看能力、发起权限变更和查看运行状态都从同一个入口开始。
- Resource Management now tightens its workbench language and layout: the primary panel is named Resource Management, action triggers read as operation buttons, and the resource list has a clear title and count instead of appearing as a loose table.
- 资源管理页现在进一步收束工作台用词和布局：主面板命名为“资源管理”，操作入口呈现为明确按钮，资源清单带有标题和数量，不再像松散表格。
- The production journey checkpoint now uses a two-line status layout with wrapping stages, keeping the next safe action visible without squeezing the resource workbench.
- 生产路径提示现在改为两层状态布局，阶段可自然换行；在不挤压资源工作台的前提下保留下一步安全动作。
- Resource, access, and permission views now translate MCP capability governance scenario resource names into business labels, so generated run identifiers no longer dominate primary resource titles.
- 资源、访问和权限页面现在会把 MCP 能力治理场景中的资源名转成业务标签，避免生成的运行标识占据主标题。
- Resource Management copy now uses resource status/configuration wording instead of lifecycle wording on visible operator paths.
- 资源管理页可见文案现在使用“资源状态/资源配置”等表达，不再在操作路径上使用“生命周期”。
- Resource Management now collapses the Agent registry and contract matrix into an Advanced resource details section, keeping the primary operator path focused on the resource workbench.
- 资源管理页现在默认收起 Agent 注册表和契约矩阵，放入“高级资源明细”，让主路径聚焦资源工作台。
- Resource Management now separates the primary Create Agent command from secondary maintenance commands, and resource command dialogs use standalone forms instead of card-in-card panels.
- 资源管理页现在把“创建 Agent”主动作和密钥、凭据、策略等维护动作分开呈现；资源操作弹窗使用独立表单，不再出现卡片套卡片。
- Access Query now explains missing setup prerequisites inline and links operators to Resource Management or Tool Capabilities before they can run a live access query.
- 访问查询现在会在缺少必要配置时直接说明原因，并在执行实时查询前引导管理员进入资源管理或工具能力页面补齐配置。
- Resource Management now shows access-query readiness gaps when partial resources exist, making missing caller Agents, target services, or tool capabilities visible before operators return to Access Query.
- 资源管理现在会在已有部分资源但仍无法访问查询时展示“访问查询准备度”缺口，让缺调用方 Agent、目标服务或工具能力的问题在返回访问查询前就能看清。
- System self-check advanced settings and runtime details now use explicit button-like disclosure actions, making optional diagnostic panels easier to recognize without exposing their forms by default.
- 系统自检页的高级配置和运行明细现在使用更明确的按钮式展开入口，默认不暴露表单，同时保留排查能力。
- System self-check now shows business-readable tenant and workspace labels in the top context strip while preserving raw scope IDs in hover titles.
- 系统自检顶部上下文现在展示业务可读的租户和工作区名称，并在悬停标题中保留原始范围 ID。
- System self-check step rows now show operator-readable state descriptions instead of raw generated tenant, workspace, and run identifiers, while retaining the raw detail in hover titles.
- 系统自检的检查项明细现在展示面向管理员的状态说明，不再在主界面暴露生成的租户、工作区和运行 ID；原始明细仍保留在悬停标题中便于排障。
- System self-check runtime details now open with business-readable runtime scope and decision summaries, with run and tenant IDs grouped under diagnostic identifiers.
- 系统自检的运行明细现在优先展示“运行范围”和“运行判定”摘要，运行 ID 和租户 ID 统一下沉到“排障标识”区域。
- Resource Management now renders an empty resource list as a compact setup prompt instead of showing table column headers with no rows.
- 资源管理现在会把空资源清单展示为紧凑的配置引导，不再在无资源时显示没有行的表格列头。
- Route policy lists now use the same compact empty-state treatment instead of rendering an empty table row.
- 路由策略列表现在使用一致的紧凑空态，不再渲染只有空行的表格。
- Capability catalogs now use a compact setup prompt when no tools have been discovered, while filtered no-result states keep the table context.
- 工具能力目录在尚未发现任何能力时改为紧凑配置引导；只有筛选无结果时才保留表格语境。
- Administrator access management now uses a compact empty state instead of rendering an empty eight-column table.
- 管理员访问管理在没有管理员记录时改为紧凑空态，不再显示八列表格空壳。
- Management audit now uses a compact empty state instead of rendering an empty audit table.
- 管理审计在没有事件时改为紧凑空态，不再显示空审计表格。
- Resource Management now hides the redundant resource-list empty card when no resources exist, leaving the resource operation entry and the Agent registry empty state as the only setup guidance.
- 资源管理在尚无资源时不再额外展示“暂无受管资源”空卡，只保留资源操作入口和 Agent 注册表空态作为配置引导。
- Runtime Audit now keeps an empty Management Audit section behind a compact disclosure, while still showing the audit table directly once management events exist.
- 运行审计页现在会把空的管理审计区收进紧凑展开项；一旦存在管理事件，仍直接展示审计表格。
- Access Profile page titles now align with the navigation label, using "Access Profile / 权限画像" instead of the broader tenant-console wording.
- 权限画像页面标题现在与导航一致，不再使用更泛的“租户权限控制台”表述。
- Resource Management row actions now keep resource context while opening credential actions in place and routing capability, permission, and runtime follow-ups with focused handoff state.
- 资源管理的行级操作现在会保留资源上下文：凭据操作就地打开，能力、权限和运行后续动作带着上下文进入对应工作区。
- Resource Management now keeps a selected resource context panel visible, showing tenant/workspace scope, lifecycle health, capability, permission, runtime counts, and the recommended next action before operators jump across workspaces.
- 资源管理现在常驻展示选中资源上下文，包含租户/工作区范围、生命周期状态、能力、授权、运行计数和推荐下一步，管理员跨工作区处理前不会丢失当前资源背景。
- Resource Management action forms now preserve selected resource context and prefill safe Agent, credential, and policy fields when launched from a lifecycle row.
- 资源管理的操作表单现在会保留选中资源上下文；从生命周期行打开时，会自动带入可安全推断的 Agent、凭据和策略字段。
- Resource Management operation forms now block duplicate submits while Agent, key, credential, and policy mutations are running.
- 资源管理的操作表单现在会在 Agent、密钥、凭据和策略变更执行期间阻止重复提交。
- Resource Management now separates successful resource mutations from follow-up refresh failures, keeps one-time keys visible, and shows a compact resource-status freshness line with manual refresh.
- 资源管理现在会区分资源变更成功和后续刷新失败，保留一次性密钥展示，并在页面上显示紧凑的资源状态新鲜度与手动刷新入口。
- Resource Management now immediately reflects returned Agent and route-policy changes in the local workbench before follow-up refresh, so successful creates, status changes, credential rotations, and policy disables stay visible even if the refresh is stale.
- 资源管理现在会在后续刷新前先把 API 返回的 Agent 和路由策略变更写入本地工作台；创建、状态变更、凭据轮换和策略禁用成功后，即使刷新过期也能在界面中看到结果。
- Resource Management now applies the same refresh-failure separation to Agent status changes and policy disablement, so completed cleanup operations are not reported as failed when only the follow-up refresh failed.
- 资源管理现在把同样的刷新失败分离机制应用到 Agent 状态变更和策略禁用，避免清理操作已经完成却因后续刷新失败被误报为失败。
- Capability Governance now keeps newly created tenant/workspace/caller grant chains visible even if the follow-up console refresh fails, and reports the stale grant list separately from the completed write.
- 能力治理现在会在后续控制台刷新失败时仍保留刚创建的租户/工作区/调用方授权链，并将“授权清单未刷新”与“写入已完成”分开提示。
- Capability Governance now switches the catalog primary action to refresh capabilities when the selected target has no tools, instead of opening an unusable grant-chain form.
- 能力治理在所选目标暂无工具能力时，会把目录主动作切换为刷新能力，不再打开无法完成的授权链表单。
- Capability Governance now routes targets with only pending capabilities to capability review first, and only shows grant-chain creation once at least one capability is approved.
- 能力治理在目标只有待审能力时会先引导复核能力，至少有一个能力已批准后才显示创建授权链主动作。
- Capability Governance now disables grant-chain submission until required context is complete, and missing caller Agents are handled inside the form with a direct Resource Management link.
- 能力治理现在会在授权上下文完整前禁用创建授权链；缺少调用方 Agent 时会在表单内提示并直接引导回资源管理。
- Resource Management one-time Agent keys are now cleared when the key modal closes, when the operator dismisses the key, when the key form changes, or when another key request starts.
- 资源管理中的 Agent 一次性密钥现在会在密钥弹窗关闭、管理员手动清除、密钥表单变更或再次创建密钥时清理明文。
- Resource Management APIs now reject duplicate Agent, key, and route-policy mutations and treat identical credential rotations as no-op updates, reducing duplicate resources from retries.
- 资源管理 API 现在会拒绝重复的 Agent、密钥和路由规则变更，并将完全相同的凭据轮换视为无变更，降低重试导致的重复资源风险。
- Browser console sessions now require a session-bound CSRF header for management writes while API key automation remains unchanged.
- 浏览器控制台会话现在会在管理写操作中校验会话绑定的 CSRF 请求头，API key 自动化调用不受影响。
- Console login now rate-limits repeated failed admin-key attempts per client while leaving authenticated API key automation unchanged.
- 控制台登录现在会按客户端限制连续失败的管理员密钥尝试，已认证的 API key 自动化调用不受影响。
- Console login lockouts now expose retry timing to the browser and show localized retry guidance instead of a generic sign-in failure.
- 控制台登录触发限流时现在会向浏览器暴露重试时间，并显示本地化的稍后重试提示，而不是普通登录失败。
- Console authentication responses are no-store and the web console now refreshes expired browser sessions back to the sign-in screen before stale management writes.
- 控制台认证响应现在禁止缓存，浏览器会话过期后会主动回到登录界面，避免继续发起过期的管理写操作。
- Resource Management now owns Agent, credential, and policy creation as the single lifecycle mutation entry; Routes and Access Policies stay focused on review/governance and route empty states back to Resource Management.
- 资源管理现在统一承接 Agent、凭据和策略创建；路由规则和访问策略页面专注审查与治理，空状态会引导回资源管理。
- Moved Permission Changes approval-decision confirmation state into a focused hook, reducing the workbench component while keeping approval, rejection, and withdraw behavior unchanged.
- 权限变更页的审批确认状态已下沉到独立 hook，减少工作台组件复杂度，同时保持审批、拒绝和撤回行为不变。
- Split Permission Changes presenter helpers and capability chip rendering out of `AiAdminPermissionWorkbench`, reducing the largest console component while preserving the permission-change journey.
- 权限变更页的展示辅助函数和能力标签渲染已从 `AiAdminPermissionWorkbench` 拆出，降低最大控制台组件复杂度，同时保持权限变更旅程不变。
- Added a public-readiness audit for v0.2.0 public preview, covering fresh clone `make check`, `make release-check`, isolated-port `make demo`, browser first-run routing, and remaining non-blocking release follow-ups.
- 新增 v0.2.0 公开预览可用性审计，覆盖干净克隆后的 `make check`、`make release-check`、隔离端口 `make demo`、浏览器首次进入路径和剩余非阻塞发布跟进项。
- Split frontend vendor dependencies into dedicated Vite production chunks so the public preview build no longer ships as one oversized JavaScript entry asset.
- 前端第三方依赖现在拆入独立 Vite 生产 chunk，公开预览构建不再以单个过大的 JavaScript 入口资产交付。
- `make demo` now automatically wires the web console API base and local CORS origin from non-default demo ports, so evaluators can avoid port conflicts without setting hidden frontend variables.
- `make demo` 现在会根据非默认 demo 端口自动配置 Web 控制台 API 地址和本地 CORS 来源，评估者遇到端口冲突时不再需要额外设置隐藏前端变量。
- Web console now has production-oriented login control: `/api/v1/auth/session`, `/api/v1/auth/login`, and `/api/v1/auth/logout` issue an HttpOnly `agent_harbor_session` cookie from configured admin keys or named admin identities, and the console blocks management views until the session is authenticated.
- Web 控制台新增面向生产的登录控制：`/api/v1/auth/session`、`/api/v1/auth/login` 和 `/api/v1/auth/logout` 会基于已配置管理员密钥或具名管理员身份签发 HttpOnly `agent_harbor_session` Cookie，控制台会在会话通过后才加载管理视图。
- Management API fetches now include browser credentials, the console login state is isolated in a `useConsoleAuth` hook, and the global Connection menu demotes `X-Admin-Key` to an advanced override instead of the primary operator login path.
- 管理 API 请求现在会携带浏览器凭据，控制台登录状态下沉到 `useConsoleAuth` hook，全局连接设置把 `X-Admin-Key` 降级为高级覆盖，不再作为管理员主登录路径。
- Web console **Resource Management** now unifies Agent, MCP tool service, credential, capability, permission, and runtime lifecycle status in one entry, with next-action buttons that route operators to capability discovery, permission changes, resource configuration, or runtime audit.
- Web 控制台新增 **资源管理** 统一入口，将 Agent、MCP 工具服务、凭据、能力、权限和运行状态收束到一个生命周期视图，并通过下一步按钮引导管理员进入能力发现、权限变更、资源配置或运行审计。
- Web console now has a first-class **Tenants & Organization** workspace: operators can review tenant hierarchy, workspace coverage, and permission ownership, then start a tenant-scoped permission change or open the tenant access profile without seeing raw tenant IDs in the main path.
- Web 控制台新增一等入口 **租户与组织**：管理员可以查看租户层级、工作区覆盖和权限管理边界，并从租户范围直接发起权限变更或查看租户权限画像，主路径不再暴露原始租户 ID。
- Tenants & Organization now collapses repeated local demo tenant batches to the latest batch for display, so repeated scenario runs do not fill the tenant tree with visually identical Headquarters / Customer Service entries.
- 租户与组织现在会把本地多轮演示留下的重复租户批次折叠为最新一轮展示，避免多次实测后租户树铺满看起来相同的“集团总部 / 客户服务中心”。
- Tenants & Organization now starts tenant-scoped permission changes through a modal confirmation form, showing the selected tenant, workspace, caller, MCP target, and access object before handing off to the full Permission Changes workflow.
- 租户与组织现在通过弹窗确认表单发起租户范围内的权限变更，先展示所选租户、工作区、调用方、MCP 目标和访问对象，再交接到完整权限变更流程。
- The tenant workspace now includes a readable access-object directory with roles, departments, and concrete member accounts, so operators can start from organization objects instead of technical subject selectors.
- 租户工作区现在新增可读的访问对象目录，展示角色、部门和具体成员账号，管理员可以从组织对象出发，而不是面对技术主体选择器。
- Primary console actions now use a stronger enterprise-blue button treatment with clearer hover states, so creation and workflow-start buttons stand out from neutral secondary actions.
- 控制台主操作按钮现在使用更明确的企业蓝视觉层级和悬停状态，让创建类、流程启动类按钮与普通辅助操作区分更清楚。
- Permission Changes top chrome now uses a lighter production-console layout: the outer nested card is removed, quick actions become a toolbar, and non-sticky tenant/status summaries render as separate lightweight blocks instead of table-like strips.
- 权限变更页顶部现在改为更轻的生产控制台布局：移除外层嵌套卡片，快捷操作改为工具栏，租户和状态摘要改为非悬浮的独立轻量信息块，不再像表格条。
- Access Query form controls now share a unified production treatment for dropdowns, text input, hover, and focus states, making the answer-first question panel feel like a single management-system workflow instead of mixed form fragments.
- 访问查询表单控件现在统一了下拉框、文本输入、悬停和焦点状态，让答案优先的问题面板更像完整的 B 端管理流程，而不是多个临时表单片段拼接。
- Access Query now uses a focused question-and-answer workspace with grouped tenant/access fields, a compact context rail, business-readable entity names, and "access object" wording instead of exposing operator-facing technical names in the primary path.
- 访问查询页现在改为聚焦的问题与答案工作台，用分组表单承载租户上下文和访问关系，右侧收纳上下文信息，主路径优先显示业务可读实体名，并将“访问用户”调整为“访问对象”。
- Capability Governance now opens as a catalog-first workspace: the page shows scope, capability inventory, and active grants by default, while grant-chain creation opens in an on-demand side panel instead of occupying the main page.
- 能力治理页现在改为清单优先工作台：默认展示范围、能力清单和已有授权，创建授权链改为按需打开侧边面板，不再常驻占用主页面。
- Web console now has an answer-first **Access Query** workspace for configured systems: operators ask whether a caller can access a target capability, see the decision chain, and carry denied decisions into Permission Changes as a one-time prefilled fix.
- Web 控制台新增配置完成后的答案优先 **访问查询** 工作区：管理员先查询调用方是否能访问目标能力，查看判定链路，并可把拒绝判定一次性带入权限变更形成预填修复。
- Permission Changes now accepts Access Query handoff context without auto-submitting or auto-generating a draft, and shows a dismissible context notice before the operator continues approval and apply.
- 权限变更现在可接收访问查询交接上下文，但不会自动提交或自动生成草案；操作员继续审批和应用前会看到可关闭的上下文提示。
- Setup-aware routing now uses a narrow `setupLoadedFromApi` signal and loads Access Query from the unscoped catalog, so non-critical dashboard endpoint fallback does not keep configured systems stuck on Getting Started.
- 配置感知路由现在使用更窄的 `setupLoadedFromApi` 信号，并让访问查询加载全局 catalog，避免非关键仪表盘端点回退时把已配置系统卡在开始使用。
- Web console now includes a first-run **Getting Started** workspace with a six-step tenant-to-go-live checklist, a pure frontend setup-readiness model, journey-ordered navigation, and empty-state actions that point operators to the next setup dependency.
- Web 控制台新增首次使用的 **开始使用** 工作区，提供租户到记录的六步检查清单、纯前端配置就绪判定、按旅程排序的导航，以及指向下一项依赖的空状态操作。
- Web console controller state is now split into domain hooks for management operations, capability governance, tenant access profiles, and the core journey; architecture tests cap `ConsoleController.tsx` state growth and keep `AiAdminPermissionWorkbench.tsx` under a guarded size limit.
- Web 控制台 Controller 状态已拆入管理操作、能力治理、租户访问画像和核心旅程等 domain hooks；架构测试现在会限制 `ConsoleController.tsx` 状态继续膨胀，并给 `AiAdminPermissionWorkbench.tsx` 设置文件规模守护。
- Added a follow-up console UI review (`docs/engineering/ui-review-2026-06-11.md`) that verifies the 2026-06-10 fixes are live in the running console and reports the next findings: the 4820-line `App.tsx` view monolith, language-snapshot result messages, missing list search/filter at scale, overloaded "Advanced settings" wording, policy-page layout confusion, self-check page alignment, and onboarding concept load.
- 新增控制台 UI 复查报告（`docs/engineering/ui-review-2026-06-11.md`），实测确认 2026-06-10 各项修复已在运行中的控制台生效，并提出下一轮 finding：`App.tsx` 4820 行视图单体、结果消息语言快照、列表页缺搜索过滤、"高级设置"一词多义、访问策略页版面混淆、系统自检页排版、上手概念负担。
- Web console Agent Registry and Capability Governance now include keyword/status filtering plus low-noise details panels; Agent row state changes move under a compact More menu so the table keeps a production-console density.
- Web 控制台 Agent 注册表和能力治理页现在提供关键词/状态筛选和低噪声详情面板；Agent 行状态变更收进紧凑的“更多”菜单，表格保持生产控制台的信息密度。
- Access Policies now opens with a policy-creation task state when empty and keeps management audit collapsed until requested, so operators can focus on creating and reviewing access rules first.
- 访问策略页在空状态下优先呈现创建策略任务，并默认收起管理审计，方便管理员先完成访问规则创建与复核。
- Web console view composition now starts moving out of `App.tsx`: NavKey page shells live in `ConsoleViews`, operational tables and policy workspace live in `OperationalViews`, and the Self-Check workbench lives in `CoreJourneyWorkbench`.
- Web 控制台视图编排已开始从 `App.tsx` 拆出：NavKey 页面壳进入 `ConsoleViews`，运营表格和访问策略工作区进入 `OperationalViews`，自检工作台进入 `CoreJourneyWorkbench`。
- Web console form, runtime-record, and go-live acceptance views are now split into owned components, and the production entry shell delegates to `ConsoleController`; `App.tsx` is now a 5-line shell with regression tests preventing view, form, or state logic from returning to the entry file.
- Web 控制台表单、运行记录和上线验收视图已拆入独立组件，生产入口外壳下沉到 `ConsoleController`；`App.tsx` 现在是 5 行入口文件，并有回归测试防止视图、表单或状态逻辑回流到入口文件。
- Added approval-request withdrawal for permission changes: REST now exposes `POST /api/v1/permission-packages/approval-requests/{id}/withdraw`, Management MCP exposes `withdraw_permission_package_approval_request`, and withdrawn requests are audited as `permission_package.approval_withdrawn`.
- 新增权限变更审批请求撤回能力：REST 提供 `POST /api/v1/permission-packages/approval-requests/{id}/withdraw`，Management MCP 提供 `withdraw_permission_package_approval_request`，撤回审计事件记录为 `permission_package.approval_withdrawn`。
- Added a draft 0.3.0 requirements document (`docs/product/0.3.0-permission-platform-requirements.md`) covering permission package resource-type expansion, an end-user self-service consumption portal, model access with budget quotas, and grant lifecycle automation, with personas, slices, and acceptance criteria.
- 新增 0.3.0 需求文档草案（`docs/product/0.3.0-permission-platform-requirements.md`），覆盖权限包资源类型扩展、普通用户自助消费门户、模型接入与预算配额、授权生命周期自动开关，并包含目标用户画像、分期切片和验收标准。
- Added a hands-on user journey review (`docs/engineering/user-journey-review-2026-06-10.md`) that walks the full permission-change journey end to end and documents draft-overwrite on runtime validation, missing duplicate-submit protection, role-blind approval, missing journey completion state, and async pending-state gaps, with a prioritized fix list.
- 新增用户操作旅程实走审查报告（`docs/engineering/user-journey-review-2026-06-10.md`），端到端真实走完权限变更旅程，记录运行验证覆盖用户草稿、重复提交无防护、审批无角色感知、旅程无完成态、异步操作缺进行中状态等问题，并给出优先级修复清单。
- Added a P0 repair report (`docs/engineering/user-journey-p0-repair-report-2026-06-10.md`) documenting the j-1/j-2 fixes, browser records, release gates, and remaining withdraw boundary.
- 新增 P0 修复报告（`docs/engineering/user-journey-p0-repair-report-2026-06-10.md`），记录 j-1/j-2 修复、浏览器记录、发布门禁和撤回能力边界。
- Added a design-system level visual review (`docs/engineering/visual-design-system-review-2026-06-10.md`) with measured findings (15 font weights, 22 text colors, 268 hard-coded color values, missing input focus ring) and a three-step token-first remediation plan.
- 新增设计系统层视觉审查报告（`docs/engineering/visual-design-system-review-2026-06-10.md`），附实测记录（15 档字重、22 种文字色、268 处硬编码色值、输入框无焦点环），并给出 token 先行的三步改造方案。
- Added a hands-on UX review of the web console (`docs/engineering/permission-console-ux-review-2026-06-10.md`) covering navigation, text truncation, duplicated context, status semantics, and visual hierarchy, with a prioritized action list for the next UI iteration.
- 新增 Web 控制台 UX 实测审查报告（`docs/engineering/permission-console-ux-review-2026-06-10.md`），覆盖导航、文本截断、上下文重复、状态语义和视觉层级，并给出下一轮 UI 迭代的优先级行动清单。
- `POST /api/v1/permission-packages/workbench:preview` now returns a read-only Permission Changes workbench projection with the draft, matching approval request, latest application, production readiness, primary action code, operator status, and ordered process steps.
- `POST /api/v1/permission-packages/workbench:preview` 现在返回只读权限变更工作台投影，汇总草案、匹配审批请求、最新应用记录、上线就绪状态、主操作代码、操作员状态和有序处理步骤。
- Web console Permission Changes has been rebuilt as an enterprise management workspace: neutral canvas, one enterprise-blue theme, step-by-step request sections, a sticky production summary, and advanced records collapsed by default.
- Web 控制台权限变更页已重做为标准 B 端管理工作台：中性灰画布、单一企业蓝主题、分步骤申请区、固定上线摘要，以及默认折叠的高级检查记录。
- Web console Permission Changes now starts with a single-task five-step permission change flow: choose object, choose permissions, submit approval, apply permissions, go-live readiness, and a collapsed advanced-checks area for supporting records.
- Web 控制台权限变更页现在改为单任务五步权限变更流程：选择对象、选择权限、提交审批、应用权限、上线就绪，以及默认折叠的高级检查记录区。
- Permission package production readiness and acceptance reports now include a stable `nextActionCode` so the web console and admin agents can localize the next safe action without parsing English text.
- 权限包上线就绪状态和上线验收报告现在返回稳定的 `nextActionCode`，Web 控制台和管理 Agent 可以本地化下一步安全动作，而不需要解析英文文本。
- Permission Changes now shows readable tenant, workspace, caller, target service, access object, and permission template labels in the main journey; raw tenant/workspace/caller/target ids and subject selectors are folded into Advanced settings for audit and troubleshooting.
- 权限变更主旅程现在默认展示可读的租户、工作区、调用方、目标服务、访问对象和权限模板；原始租户/工作区/调用方/目标 ID 以及主体选择器收进高级设置，用于审计和排障。
- Web console now exposes an accessible initial loading state and semantic inline message tones for the Permission Changes workspace, so loading, success, warning, and error states are visually and programmatically distinct.
- Web 控制台现在为权限变更工作区提供可访问的初始加载态和语义化行内消息状态，加载、成功、警告和错误在视觉与辅助技术上都可区分。
- `GET /api/v1/permission-packages/access-subjects` now returns role, department, and member access-object candidates so the Permission Changes UI can choose a business object before translating it to a technical subject selector.
- `GET /api/v1/permission-packages/access-subjects` 现在返回角色、部门和成员访问对象候选，权限变更界面可以先选择业务对象，再转换为技术主体选择器。
- The web console color system is now centered on one restrained enterprise-blue brand token, with decorative cyan treatments removed and success/warning/danger kept as separate status colors.
- Web 控制台色彩系统现在收敛为单一克制的企业蓝主题色，移除零散青蓝装饰色，同时保留成功/警告/危险作为独立状态色。
- Web console Permission Changes now labels backend-unavailable fallback mode as a read-only sample preview, and safety tests assert mutation handlers require live API data before approval, apply, validation, or report network writes.
- Web 控制台权限变更页现在把后端不可达时的兜底模式明确标记为“只读示例预览”，并用安全测试锁定审批、应用、验证和报告导出等写入入口必须先检查实时 API。
- Web console Permission Changes now names the intermediate production gate "Status Check" while keeping "Go-Live Acceptance" for the final acceptance handoff, so the main journey reads as configure, approve, apply, status check, and acceptance.
- Web 控制台权限变更页现在将中间生产门禁命名为“状态检查”，将最终记录交接保留为“上线验收”，让主旅程清晰呈现为配置、审批、应用、状态检查和验收。
- Web console Permission Changes now uses completed-state descriptions for finished approval, apply, runtime validation, and status-check steps instead of stale "waiting for next step" copy after the journey is already ready.
- Web 控制台权限变更页现在对已完成的审批、应用、运行验证和状态检查步骤使用完成态描述，避免旅程已可上线后仍显示“等待下一步”的误导文案。
- Permission Changes process navigation now prefers stronger completed local records over stale workbench preview step text, so a go-live-ready journey cannot show an approval step as still pending.
- 权限变更流程导航现在会用更强的本地完成记录覆盖滞后的工作台预览文案，避免可上线旅程里审批步骤仍显示待处理。
- Permission Changes process navigation now uses AI Admin wording for the first two steps: configure scope and approval review, instead of requester-oriented request labels.
- 权限变更流程导航现在用 AI Admin 视角命名前两步：配置范围和审批处理，不再沿用偏申请人视角的申请文案。
- Permission Changes process step buttons now expose localized screen-reader labels with step number, task name, and current validation record, instead of concatenated visible text.
- 权限变更流程步骤按钮现在提供本地化读屏标签，包含步骤序号、任务名称和当前记录，避免辅助技术读出连在一起的可见文本。
- Permission Changes reviewer queues now label folded request identifiers as trace details, keeping audit identifiers available without presenting them as the operator task.
- 权限变更审批队列现在把折叠的请求标识命名为追溯详情，保留审计排障能力，但不把技术标识表现成当前操作任务。
- Completed Permission Changes now rename the read-only reviewer queue to approval trace and refresh trace, and describe the rows as approval records instead of pending queue work.
- 已完成的权限变更现在把只读审批队列改为审批追溯和刷新追溯，并把行说明为审批记录而不是待处理队列。
- Go-Live Acceptance now suppresses generic status-check success logs and relies on the status badge, next action, and check list for the normal path, leaving the message area for actionable failures or warnings.
- 上线验收页现在隐藏普通的状态检查成功加载日志，正常路径依赖状态标识、下一步和检查列表，消息区域只留给需要处理的失败或告警。
- Go-Live Acceptance management audit rows now use a quiet "Details" disclosure for technical ids and preserve mixed-case business terms such as Agent instead of forcing badge text to lowercase.
- 上线验收页的管理审计行现在用更安静的“详情”折叠技术 ID，并保留 Agent 等中英混排业务词大小写，不再把徽标文字强制小写。
- Completed Permission Changes journeys now render reviewer queue rows as read-only records, so stale pending requests no longer show approve/reject actions after permissions are already active.
- 已完成的权限变更旅程现在会把待审批队列显示为只读记录；权限已经生效后，历史待审批项不再展示批准/拒绝操作。
- Completed Permission Changes journeys now render the applied state as a status indicator instead of a disabled primary action, so operators do not mistake completed work for a blocked button.
- 已完成的权限变更旅程现在把“已应用”呈现为状态标识，而不是禁用的主按钮，避免操作员把已完成事项误认为被阻断的操作。
- The global connection settings menu now closes when switching workspaces, keeping technical fields such as admin key, tenant id, and workspace id out of the main business journey unless explicitly reopened.
- 全局连接设置菜单现在会在切换工作区时自动收起，管理员密钥、租户 ID、工作区 ID 等技术字段不会停留在主业务旅程中，除非用户主动重新打开。
- Closed connection settings now explicitly hide the popover content in CSS, preventing admin key and scope fields from overlaying business pages when the details state is closed.
- 连接设置关闭后现在会通过 CSS 明确隐藏弹层内容，避免管理员密钥和范围字段在业务页面上继续覆盖显示。
- Go-Live Acceptance now promotes "Export report" to the primary action when status checks are ready, while keeping "Run status check" as a secondary re-check action.
- 上线验收在状态检查已通过时会把“导出验收报告”提升为主操作，同时把“执行状态检查”保留为辅助复检操作。
- Completed Permission Changes journeys now keep a single primary "Export report" action in the task header, while the completion card exposes secondary exits such as "Download acceptance report", access profile, and new change.
- 已完成的权限变更旅程现在只在任务页头保留一个主按钮“导出验收报告”，完成卡里的“下载验收报告”、权限画像和新建变更都作为辅助出口呈现。
- Permission Changes workbench preview no longer returns capability-count ratios on the request step, so completed request steps do not look partially incomplete in the process navigation.
- 权限变更工作台预览不再在“填写申请”步骤返回能力数量比例，避免已完成的申请步骤在流程导航里看起来像“部分完成”。
- Permission Changes process navigation now also suppresses request-step capability ratios on the frontend, so stale previews cannot show misleading `2/3` request progress.
- 权限变更流程导航现在也会在前端屏蔽“填写申请”的能力数量比例，避免旧预览数据继续显示误导性的 `2/3` 进度。
- Tenant Access Profile grant chains now keep grant, workspace-assignment, workspace, target, and capability technical ids in collapsed technical details instead of showing raw ids in the main record rows.
- 租户访问画像的授权链现在把租户授权、工作区分配、工作区、目标和能力等技术 ID 收进折叠详情，主记录行不再直接展示原始 ID。
- Tenant Access Profile instance and trace rows now show business caller, target, access-object, and localized decision-reason labels while moving caller ids, instance-assignment ids, and subject selectors into collapsed technical details.
- 租户访问画像的实例授权和追踪记录行现在展示业务调用方、目标、访问对象和本地化判定原因，并把调用方 ID、实例分配 ID、主体选择器收进折叠技术详情。
- Tenant Access Profile handoff now pins the completed permission-change scope, including capability, above the record controls and retitles the filter area as an optional viewing-scope adjustment.
- 租户访问画像交接态现在会在验收控制区上方固定展示已完成权限变更范围，并补上能力维度；筛选区在交接态改为可选的查看范围调整。
- Runtime Audit now shows business caller/target names, localized route and decision-reason labels, and keeps run id, route keys, and capability ids inside advanced technical details.
- 运行审计现在展示业务调用方/目标、中文化路由和判定原因，并把运行批次、路由键和能力 ID 收进高级技术详情。
- TechnicalId is now shared across dense console workspaces, preserving the same shortened, copyable identifier treatment outside the main business path.
- TechnicalId 现在作为共享组件用于密集控制台视图，在主业务路径外保持一致的缩略和复制体验。
- Capability Governance grant creation now uses business tenant, workspace, caller, and access-object pickers, with custom subject selectors kept in advanced settings.
- 能力治理创建授权链现在使用业务租户、工作区、调用方和访问对象选择器，自定义主体选择器收进高级设置。
- Runtime navigation wording now separates the "Runtime & Audit" group from the "Runtime Audit" workspace and uses a runtime-record empty state instead of legacy audit-trace copy.
- 运行导航文案现在区分“运行与审计”分组和“运行审计”工作区，空态改为运行记录，不再沿用旧的审计追踪措辞。
- Shared console empty states now use a structured icon, title, and detail layout with stable tokenized spacing instead of single-line gray placeholders.
- 控制台通用空态现在使用统一图标、标题和说明结构，并采用稳定的 token 化间距，不再是单行灰色占位文案。
- Dense table actions now distinguish neutral state changes from destructive disables, so ordinary Agent status changes no longer inherit danger styling.
- 密集表格操作现在区分普通状态切换和破坏性禁用，Agent 的普通状态变更不再沿用危险按钮样式。
- Permission readiness messages now use business labels for tenant, workspace, caller, and access object instead of technical ID/selector field names.
- 权限就绪提示现在使用租户、工作区、调用方、访问对象等业务字段，不再暴露技术 ID 或 selector 字段名。
- Agent and route-policy retry validation errors now go through i18n before they appear in operator-facing panels.
- Agent 与路由策略的重试参数校验错误现在会先经过 i18n，再展示在操作面板中。
- Completed or approval-frozen Permission Changes now render the request configuration as a read-only review state, preventing operators from editing tenant, caller, target, access-object, or template fields after the change is under approval or already active.
- 已完成或进入审批冻结的权限变更现在会把申请配置呈现为只读复核态，避免操作员在审批中或已生效后继续编辑租户、调用方、目标、访问对象或权限包。
- Locked Permission Changes now rename the request section to "Configuration Review" and switch helper copy to review language, so production-ready journeys no longer read like editable drafts.
- 已锁定的权限变更现在会把申请区切换为“配置复核”并使用复核说明，避免生产可用旅程看起来仍像可编辑草稿。
- Same-scope follow-up Permission Changes now stay on the current approval cycle instead of reusing historical application or production-readiness records while the new request is pending.
- 同范围的后续权限变更现在会停留在当前审批周期；新请求待审批时，不再复用历史应用记录或上线就绪记录。
- Active locked Permission Changes now expose a visible "New permission change" exit beside the read-only review notice, while approval-frozen requests still require the approval flow instead of bypassing withdrawal.
- 已生效的锁定态权限变更现在会在只读复核提示旁提供可见的“新建权限变更”出口；审批冻结中的请求仍通过审批流程处理，避免绕过撤回。
- Starting a new Permission Change now enters an isolated draft mode that ignores historical approval, application, and readiness records until the operator submits the new request.
- 新建权限变更现在会进入独立草稿模式，在操作员提交新请求前不会重新吸附历史审批、落地和就绪记录。
- Permission Changes now labels the header secondary action by stage: early drafts review the process, validation-ready journeys review acceptance details, and completed journeys open the access profile.
- 权限变更页头辅助动作现在按阶段命名：早期草稿查看处理流程，进入验证后查看验收明细，完成后查看权限画像。
- `make ai-admin-browser-journey` now starts the API with split requester and reviewer admin identities by default, and the approval scenario verifies that requester-key impersonation of the reviewer is rejected before the real reviewer approves.
- `make ai-admin-browser-journey` 现在默认用分离的申请人与审批人管理身份启动 API，并在审批场景中先验证申请人 key 冒充审批人会被拒绝，再由真实审批人批准。
- Web console Permission Changes now treats not-yet-requested and pending approvals as pending work instead of production blockers, puts the next safe action in the task header, and keeps the tenant access profile in the dedicated Access workspace.
- Web 控制台权限变更页现在把未发起和待处理审批呈现为待处理事项而非生产阻断，在任务页头直接给出下一步安全动作，并将租户访问画像保留在独立的权限工作区。
- Added an official MCP TypeScript SDK demo service under `scripts/real-mcp`, plus `make real-mcp`, so the local approval journey can run against a real Streamable HTTP MCP server.
- 新增位于 `scripts/real-mcp` 的官方 MCP TypeScript SDK 演示服务和 `make real-mcp`，本地审批主旅程可以连接真实 Streamable HTTP MCP 服务验证。
- The web console now defaults to Permission Changes as the production approval and readiness workspace, while the former Cockpit is renamed Self-Check for lower-level core permission loop validation.
- Web 控制台现在默认进入权限变更与上线就绪工作台；原 Cockpit 降级并重命名为自检，用于底层核心权限链路验证。
- Permission package templates now expose a stable version.
- Permission package application records are persisted in memory and PostgreSQL and returned from `POST /api/v1/permission-packages:apply`.
- `GET /api/v1/permission-packages/applications` lists permission package applications by tenant subtree, workspace, template, target, caller instance, and limit.
- `GET /api/v1/permission-packages/applications/health` now returns read-only ready, drifted, and needs-review health summaries derived from each application's impact review.
- `GET /api/v1/permission-packages/applications/health` 现在返回只读落地状态汇总，根据影响复核派生正常、已漂移和需复核状态。
- `GET /api/v1/permission-packages/applications/{id}/impact` now returns read-only application impact with created object status, capability manual-review rows, and rollback review steps.
- `GET /api/v1/permission-packages/applications/{id}/impact` 现在返回只读影响复核，包括已创建对象状态、能力人工评审项和回滚评审步骤。
- `GET /api/v1/permission-packages/applications/{id}/impact` now also returns a read-only remediation plan with ordered manual-review, drift-investigation, grant-disable, and final verification actions.
- `GET /api/v1/permission-packages/applications/{id}/impact` 现在还返回只读处置计划，包括按顺序排列的人工评审、漂移调查、授权禁用和最终校验动作。
- `GET /api/v1/permission-packages/applications/{id}/impact` now includes stable rollback and remediation `blockerCodes` for missing grant objects, inactive grant objects, and applications without recorded allowed capabilities.
- `GET /api/v1/permission-packages/applications/{id}/impact` 现在为缺失授权对象、未启用授权对象、无已记录允许能力的应用返回稳定的回滚与处置 `blockerCodes`。
- `GET /api/v1/permission-packages/applications/{id}/impact?rehearsal=grant_drift` now returns a response-only drift rehearsal with rehearsal metadata, simulated missing/inactive grant blockers, and read-only remediation actions without mutating permission state.
- `GET /api/v1/permission-packages/applications/{id}/impact?rehearsal=grant_drift` 现在返回仅影响响应的漂移演练，包含演练元数据、模拟的缺失/未启用授权阻断和只读处置动作，不会写入权限状态。
- `POST /api/v1/permission-packages:preflight` now returns read-only apply preflight with blockers, warnings, planned grant objects, approval readiness, data-scope fit, and existing grant-chain records before permission writes.
- `POST /api/v1/permission-packages:preflight` 现在返回只读应用前预检，在写入权限前展示阻断项、风险提示、计划授权对象、审批就绪状态、数据范围匹配和已有授权链记录。
- `GET /api/v1/permission-packages/production-readiness` now returns a read-only production go/no-go gate that combines preflight, latest application, health, impact, access-profile, runtime trace, and applied audit records.
- `GET /api/v1/permission-packages/production-readiness` 现在返回只读上线门禁，汇总预检、最新应用、落地状态、影响复核、访问画像、运行追踪和应用审计记录。
- `GET /api/v1/permission-packages/production-readiness/report` now exports a bounded read-only JSON acceptance report for the production readiness decision.
- `GET /api/v1/permission-packages/production-readiness/report` 现在导出有边界的只读 JSON 验收报告，用于说明上线就绪状态。
- Management MCP now exposes `list_permission_package_applications` for admin agents to review applied template versions, created assignment ids, capability ids, and data scopes.
- Management MCP now exposes `preflight_permission_package` so admin agents can verify permission package safety before calling `apply_permission_package`.
- Management MCP 现在提供 `preflight_permission_package`，管理 Agent 可以在调用 `apply_permission_package` 前验证权限包安全性。
- Management MCP now exposes `check_permission_package_production_readiness` so admin agents can ask for the same production go/no-go result without calling each acceptance endpoint separately.
- Management MCP 现在提供 `check_permission_package_production_readiness`，管理 Agent 可以直接获取同一套上线就绪状态，而不必分别调用每个检查端点。
- Management MCP now exposes `export_permission_package_production_report` so admin agents can produce the same bounded acceptance report for handoff.
- Management MCP 现在提供 `export_permission_package_production_report`，管理 Agent 可以生成同一份有边界的验收报告用于交接。
- Permission package drafts now include a deterministic `policyGate` that allows direct apply for low-risk packages and requires approval for write, export, admin, high-risk, critical-risk, confidential, or restricted allowed capabilities.
- Permission package approval requests are now persisted in memory and PostgreSQL so approval-required drafts can be reviewed and applied with structured records.
- `POST /api/v1/permission-packages/approval-requests`, `GET /api/v1/permission-packages/approval-requests`, approve, and reject endpoints now provide the approval-request loop for permission packages.
- `POST /api/v1/permission-packages:apply` now accepts `approvalRequestId` and rejects pending, rejected, missing, or mismatched approval requests before writing permissions.
- Permission package approval requests now expire after 24 hours and are consumed transactionally by the first successful package application, so expired, already-used, or concurrently reused approvals cannot write permissions.
- Management MCP now exposes `create_permission_package_approval_request`, `list_permission_package_approval_requests`, `approve_permission_package_approval_request`, and `reject_permission_package_approval_request`.
- Web console Permission Changes now shows the latest permission package application record after a successful apply.
- Web console Permission Changes now includes a read-only application health panel with healthy, drifted, and review-needed rows plus one-click impact review in English and Simplified Chinese.
- Web 控制台权限变更页现在提供只读落地状态面板，以中英双语展示正常、已漂移和需复核应用，并可一键进入影响复核。
- Web console Permission Changes now includes a read-only application impact review panel under application record, with created/active/missing object counts, grant-object rows, capability manual-review rows, and rollback review steps in English and Simplified Chinese.
- Web 控制台权限变更页现在在应用记录下提供只读影响复核，以中英双语展示已创建/有效/缺失对象数量、授权对象行、能力人工评审行和回滚评审步骤。
- Web console Permission Changes now renders the read-only remediation plan for a permission package application in English and Simplified Chinese, without adding rollback execution controls.
- Web 控制台权限变更页现在以中英双语展示权限包应用的只读处置计划，且不提供回滚执行控件。
- Web console Permission Changes now localizes rollback and remediation blockers from stable blocker codes instead of exposing raw backend text.
- Web 控制台权限变更页现在通过稳定 blocker code 本地化回滚与处置阻塞原因，不再直接暴露后端原始文本。
- Web console Permission Changes now includes a read-only **Rehearse drift** action beside impact review so operators can preview drift blockers and then switch back to the real ready impact.
- Web 控制台权限变更页现在在影响复核旁提供只读 **演练漂移** 动作，操作员可预览漂移阻断并切回真实 ready 影响。
- Web console Permission Changes now includes an Apply Preflight panel and blocks live apply when preflight reports blockers.
- Web 控制台权限变更页现在提供应用前预检面板，并在预检返回阻断项时阻止实时应用。
- Web console Permission Changes now includes a Production Readiness panel in English and Simplified Chinese, showing ready, review-needed, or blocked status with runtime and audit records.
- Web 控制台权限变更页现在提供中英双语上线就绪状态面板，展示可上线、需复核或阻断状态，并列出运行和审计记录。
- Web console Permission Changes can export the read-only production acceptance report as local JSON from the Production Readiness panel.
- Web 控制台权限变更页现在可以在上线就绪状态面板中把只读上线验收报告导出为本地 JSON。
- Web console Permission Changes now shows policy-gate status and disables direct apply when a package requires approval.
- Web console Permission Changes now exposes the approval-required package path with create approval request, approve, reject, and approved apply controls in English and Simplified Chinese.
- Web console Permission Changes now includes a Approval queue for routed pending approval requests, with approver-scoped refresh plus approve/reject actions in English and Simplified Chinese.
- Web 控制台权限变更页现在提供待审批请求，可按审批人刷新已路由的待处理审批，并以中英双语完成批准/驳回操作。
- Web console now includes a read-only effective permission explanation panel backed by `GET /api/v1/access-decisions:explain`, showing allow/deny outcome, decision layers, data scopes, and next actions in English and Simplified Chinese.
- Web 控制台现在提供只读权限判定说明面板，由 `GET /api/v1/access-decisions:explain` 驱动，以中英双语展示允许/拒绝结果、判定层、数据范围和下一步动作。
- Web console Permission Changes now includes a runtime validation flow that creates a three-level tenant tree, discovers support tools, approves and applies a permission package, runs subject-scoped allow/deny MCP calls, and surfaces profile plus audit records.
- Web console Permission Changes now shows runtime checks for API, MCP tool service, subject-header CORS, private-upstream mode, and live data source before running validation.
- Added `make scenario-permission-package-approval` to prove the approval-required permission package journey with local MCP discovery, apply preflight, approval, approved apply, runtime allow/deny, access-profile, application, audit, production readiness, and production acceptance report checks.
- 新增 `make scenario-permission-package-approval`，用于验证需要审批的权限包旅程，包括本地 MCP 发现、应用前预检、审批、已审批应用、运行时允许/拒绝、访问画像、应用记录、审计、上线就绪状态和上线验收报告检查。
- Added `make ai-admin-browser-journey` to start the local browser stack, verify subject-header CORS, and run the approval-required journey as a release-candidate gate.
- `make ai-admin-browser-journey` now passes its isolated frontend origin into the API CORS allow-list, so release-candidate browser gates can run on non-default local ports while still verifying `X-AgentHarbor-Subject-Id`.
- `make ai-admin-browser-journey` 现在会把隔离前端 origin 传入 API CORS 白名单，因此发布候选浏览器门禁可以在非默认本地端口运行，并继续验证 `X-AgentHarbor-Subject-Id`。
- Added `make production-hardening` and a CI gate to verify admin-key enforcement, permission-package and management MCP protection, default private-upstream rejection, and public MCP endpoint registration before release-readiness claims.
- Permission package approval queues can now be filtered by configured approver routing rules, and approve/reject operations enforce reviewer tenant-subtree and workspace scope when `AGENT_HARBOR_APPROVAL_REVIEWERS` is configured.
- 权限包审批队列现在可按已配置审批人路由规则过滤；配置 `AGENT_HARBOR_APPROVAL_REVIEWERS` 后，批准/驳回会强制校验审批人的租户子树和工作区范围。
- Permission package approvals now snapshot per-capability configuration fingerprints and reject apply/preflight when a capability's effective permission configuration drifts after approval.
- 权限包审批现在会快照每个能力的有效权限配置指纹；审批后能力配置发生漂移时，应用和预检都会拒绝旧审批。

### Changed

- Management MCP tool-catalog metadata is now version `2`, and the web console requires `safety`, `access`, and `lifecycle` metadata before allowing admin-agent automation.
- Management MCP 工具目录元数据现在升级为版本 `2`，Web 控制台会要求同时具备 `safety`、`access` 和 `lifecycle` 元数据后，才允许管理 Agent 自动执行。
- The web console now writes `#go-live` for the go-live status workspace while still accepting legacy `#evidence` links for compatibility.
- Web 控制台现在将上线状态工作区写入为 `#go-live`，同时继续兼容旧的 `#evidence` 链接。
- Legacy `#evidence` browser hash navigation now canonicalizes back to `#go-live`, so copied old links do not leave historical route wording visible after load.
- 旧版 `#evidence` 浏览器 hash 现在会自动归一为 `#go-live`，复制旧链接进入后也不会长期显示历史路由用词。
- Public product docs now use records, acceptance report, and go-live material wording instead of forensic-style prose, while keeping stable API and tool names unchanged.
- 公开产品文档现在统一使用记录、验收报告和上线材料等表述，不再在可读正文中使用带侦查感的说法，同时保留稳定 API 和工具名称不变。
- The web console now lazy-loads heavy workspace panels for AI Admin, Capability Governance, and Tenant Organization, keeping the main production entry under Vite's default chunk warning budget without raising the limit.
- Web 控制台现在会懒加载 AI 管理、工具能力治理和租户组织三块重面板，在不调高 Vite 默认阈值的前提下让生产主入口低于 chunk 警告预算。
- Capability Governance now shows a dismissible Resource Management handoff notice when operators arrive from a resource's "review capabilities" action, keeping the selected target, tenant, and workspace context visible through capability discovery.
- 工具能力页现在会在用户从资源管理的“发现能力”动作进入时展示可关闭的上下文提示，保留目标、租户和工作区信息，避免能力发现流程丢上下文。
- System Check no longer repeats the Agent Registry panel, keeping resource lifecycle work centralized in Resource Management and reducing cockpit page clutter.
- 系统自检不再重复展示 Agent 注册表，让资源生命周期工作继续集中在资源管理页，减少自检页的信息混杂。
- Resource Management now shows compact inline guidance inside the operation center when no resources exist, giving first-time operators a clear next step without adding another empty card.
- 资源管理现在在无资源时把紧凑提示放进操作中心，让首次使用者明确下一步，同时避免再新增一张空态卡片。
- Resource Management advanced maintenance now uses a balanced registry/contract layout with a unified drawer background and shadowless inner sections, reducing the disconnected-card feel on wide screens.
- 资源管理的高级维护区现在采用更均衡的注册表/契约布局，并统一抽屉背景、去掉内部卡片阴影，降低宽屏下模块散落的感觉。
- The production journey checkpoint now renders as a compact wide-screen context bar with current action, stages, and next action in one row, reducing first-viewport weight without losing journey context.
- 生产路径提示现在在宽屏下改为紧凑上下文条，将当前动作、阶段和下一步收进同一行，减少首屏占用但不丢失流程上下文。
- Agent Registry empty states now use a tighter list-level density, reducing the icon, copy size, and empty-area height so no-data pages look less like unfinished demo tables.
- Agent 注册表空态现在采用更紧凑的列表级密度，降低图标、文案字号和空白区域高度，让无数据页面不再像未完成的 Demo 表格。
- Web console panels now remove decorative "open" and "more" header icon buttons unless a real action is attached, keeping visible buttons reserved for executable operator tasks.
- Web 控制台面板现在移除没有真实动作的“打开 / 更多”标题栏图标按钮，只在确实可执行的操作上展示按钮，减少误导性的视觉入口。
- Access Query now renders its tenant/workspace and caller/target/capability fields inside one restrained condition panel instead of nested group cards, making the primary query path feel closer to a standard B2B management form.
- 访问查询现在把租户/工作区和调用方/目标/能力字段收进同一个克制的条件区，不再呈现为多层分组卡片，让主查询路径更接近标准 B 端管理表单。
- Agent Registry empty state now stays in Resource Management, using compact left-aligned guidance that points operators to the in-page Create Agent action instead of sending them back to Getting Started.
- Agent 注册表空态现在留在资源管理页，用更紧凑的左对齐提示引导管理员使用页内“创建 Agent”入口，不再跳回“开始使用”。
- Resource Management now removes the duplicate selected-row action: the selected resource row shows a focused-state label, while the context panel remains the single recommended operation entry.
- 资源管理页现在移除选中资源行里的重复操作入口：选中行只展示当前关注状态，推荐操作统一保留在上下文面板。
- Getting Started now uses a guided first-run layout with a prominent current step, nearby primary action, compact progress summary, and tighter checklist instead of a wide table-like workspace.
- 开始使用页现在改为首次接入向导布局，突出当前下一步、就近展示主操作、压缩进度摘要和检查清单，不再像一张横向大表。
- Getting Started and the audit navigation now use go-live status wording instead of acceptance-material wording for the operator-facing final step.
- 开始使用页和审计导航现在将面向操作员的最后一步表述为上线状态，不再在主流程里使用上线验收。
- Permission-package approval request list responses are normalized before controller merge, preventing malformed or compatibility fallback payloads from clearing the console during handoff or approval review.
- 权限包审批请求列表响应会在进入控制器合并前归一化，避免异常响应或兼容回退 payload 在交接或审批复核时清空控制台。
- Web console wording now separates Technical overrides, Filter settings, Trace details, and Technical details, adds expand/collapse trace controls to Runtime Audit, reshapes System Self-Check into structured configuration/runtime grids, and adds a concise in-product permission concept guide.
- Web 控制台现在区分“技术覆盖、筛选条件、追踪详情、技术详情”，运行审计新增追踪详情统一展开/收起，系统自检改为结构化配置/运行摘要网格，并在权限变更中加入轻量概念速览。
- README Permission Changes onboarding is now split into bilingual validation and local-run steps instead of long dense paragraphs.
- README 权限变更上手说明现在拆成中英双语的验证内容和本地运行步骤，不再使用大段密集说明。
- Web console Permission Changes now lets the original requester withdraw a pending approval request from the main approval flow, confirms the action, clears approval-dependent records, and returns the journey to a safe submit-again state.
- Web 控制台权限变更页现在允许原申请人在主审批流程中撤回待审批请求，撤回前二次确认，撤回后清空依赖该审批的验收状态，并回到可重新提交的安全状态。
- Web console Permission Changes now shows reviewer context before approval resolution, requires an explicit confirmation for approve/reject decisions, requires a rejection reason, and shares one busy guard across the main approval, apply, validation, and report actions.
- Web 控制台权限变更页现在会在审批处理前展示审批人上下文，批准/拒绝必须先确认，拒绝必须填写理由，并在审批、应用、验证和报告动作之间共享统一进行中保护。
- Web console Permission Changes now shows a concrete completion state after production readiness, with exits to export a report, review the access profile, or start a new permission change; advanced-check success load messages are hidden while actionable warnings and errors remain visible.
- Web 控制台权限变更页现在会在生产就绪后显示明确完成态，并提供导出验收报告、查看权限画像、开始新变更三个出口；高级检查区隐藏成功加载类噪声消息，同时保留需要处理的告警和错误。
- Web console Permission Changes process steps are now clickable anchors for configuration, permissions, approval, apply, and readiness sections, so operators can navigate the full flow without manually hunting through the page.
- Web 控制台权限变更页的处理流程步骤现在可点击定位到配置、权限、审批、应用和就绪区块，操作员不用手动在页面里查找下一步。
- Web console Permission Changes now uses one authoritative journey status, a first-screen task strip for current status, permission package, and next action, plus business-readable reviewer queue rows with raw ids kept inside technical details.
- Web 控制台权限变更页现在使用唯一权威的旅程状态，并用首屏任务条展示当前状态、权限包和下一步；审批队列优先展示业务可读信息，原始 ID 收进技术详情。
- Web console Permission Changes now keeps the process panel visible at 1024px desktop widths, switches the context and task strips to a single-column mobile layout, and points the completed quick action to the access profile instead of rerunning validation.
- Web 控制台权限变更页现在在 1024px 中窄桌面宽度仍保留处理流程栏，并在移动端将上下文条和任务条切成单列；完成态快捷操作会指向权限画像，而不是继续提示运行验证。
- Tenant Access Profile now shows business tenant names in the tenant-scope list and folds raw tenant, workspace, and subject identifiers into advanced technical details after Permission Changes handoff.
- 租户访问画像现在在租户范围列表优先展示业务租户名，并在权限变更交接后把原始租户、工作区和主体标识收进高级技术详情。
- Permission Changes, Tenant Access Profile, and Capability Governance now show localized business capability names such as Search customers, Update tickets, and Export contracts in primary UI; Capability Governance grant-chain rows also prefer business tenant names over tenant ids.
- 权限变更、租户访问画像和能力治理现在在主界面展示“查询客户、更新工单、导出合同”等业务能力名称；能力治理授权链主行也优先展示业务租户名，而不是租户 ID。
- Permission Changes now treats applied or production-ready requests as approval-resolved in the main approval step, so stale pending queue items no longer make a completed journey look unapproved.
- 权限变更页现在会把已应用或已上线的请求视为主审批步骤已闭环，旧的待审批队列项不再让完成态旅程看起来仍未审批。
- Permission Changes now uses a neutral approval-step title in Simplified Chinese, separating the step state from the "submit for approval" action.
- 权限变更页中文主流程现在使用中性的“审批处理”步骤标题，将步骤状态和“提交审批”按钮动作区分开。
- Permission Changes now treats production-ready records as completed runtime validation in the final step, so completed journeys no longer ask operators to run validation again.
- 权限变更页现在会把上线就绪记录视为运行验证已完成，完成态不再提示操作员再次执行运行验证。
- Permission Changes now changes the disabled apply button to Applied after an application exists, making repeated apply unavailable and visually clear.
- 权限变更页现在会在应用记录存在后把禁用的应用按钮显示为“已应用”，明确避免重复应用误导。
- Capability Governance now localizes caller and target service names in selectors and table rows, so demo MCP targets no longer appear as raw English system names.
- 能力治理页现在会在选择器和表格行中本地化调用方与目标服务名称，示例 MCP 目标不再以原始英文系统名出现在主界面。
- Permission Changes now renders default tenant/workspace context as business labels and Capability Governance uses localized capability summaries and scope labels instead of raw fallback ids or English MCP descriptions.
- 权限变更页现在会把默认租户/工作区上下文显示为业务名称，能力治理页也会使用本地化能力摘要和数据范围标签，不再把兜底 ID 或英文 MCP 描述顶到主界面。
- Permission Changes now localizes the default security approver display name in the approval step, while keeping the underlying reviewer identity unchanged for API validation.
- 权限变更页现在会在审批步骤本地化默认安全审批人展示名，同时保留底层审批人身份用于 API 校验。
- Tenant Access Profile now shares the same business data-scope labels and default-tenant presenter as Permission Changes, so direct access-profile review no longer exposes `default`, `L0`, or raw region codes in the primary path.
- 租户访问画像现在复用与权限变更一致的数据范围和默认租户展示逻辑，直接进入画像页时主路径不再暴露 `default`、`L0` 或原始区域码。
- Go-live Acceptance now localizes management audit actions, resource types, actors, and summaries while moving raw resource ids into expandable technical details.
- 上线验收页现在会本地化管理审计的操作、资源类型、操作者和摘要，并把原始资源 ID 收进可展开的技术详情。
- Go-live Acceptance now opens with a go-live acceptance workflow that shows current permission-change context, readiness status, next actions, and progress before historical record tables.
- 上线验收页现在先展示上线验收工作台，明确当前权限变更上下文、就绪状态、下一步动作和进度，再展示历史记录表。
- Workspace navigation now writes the active workspace to the URL hash, so refreshing or reopening `#go-live` keeps operators in the same go-live acceptance context.
- 工作区导航现在会把当前工作区写入 URL hash，刷新或重新打开 `#go-live` 时仍停留在同一个上线验收上下文。
- Go-live Acceptance now loads the full Permission Changes catalog when opened directly from `#go-live`, reuses the generated permission draft as the context source, and avoids showing unknown caller/target placeholders to operators.
- 上线验收现在支持直接打开 `#go-live` 时加载完整权限变更目录，并以已生成的权限草稿作为上下文来源，避免向操作员展示未知调用方/目标占位。
- Permission Changes now presents one guided go-live primary action at a time: run validation before records exist, check readiness after runtime records exist, and export a report only after the change is ready.
- 权限变更现在一次只展示一个上线主动作：缺少运行记录时执行运行验证，运行记录已具备后检查上线就绪，真正可上线后才导出验收报告。
- Permission Changes now renames the folded expert record area from Advanced Checks to Acceptance Details and clarifies that runtime validation records support the main operator flow.
- 权限变更现在把折叠的专家记录区从“高级检查项”改为“验收明细”，并明确运行验证记录是主操作流程背后的辅助证明。
- Permission Changes now changes the header secondary action to navigate to Acceptance Details instead of running validation, keeping runtime validation inside the ordered go-live step.
- 权限变更页头副操作现在改为跳转到“验收明细”，不再直接执行运行验证，确保运行验证只出现在有顺序的上线步骤中。
- Permission Changes now explicitly hides collapsed technical detail contents so raw tenant, workspace, caller, and target ids cannot leak into the primary operator path while details are closed.
- 权限变更现在显式隐藏已折叠技术详情内容，避免租户、工作区、调用方和目标原始 ID 在详情关闭时泄露到主操作路径。
- Go-live acceptance now treats applied or production-ready records as approval-satisfied, preventing conflicting "approval not requested" progress copy after permissions are already active.
- 上线验收现在会把已应用或已可上线的记录视为审批已满足，避免权限已生效后进度里仍出现“审批未发起”的冲突提示。
- Web console visual design review follow-up: design tokens now govern component colors, shadows, focus rings, button sizing, technical-id display, System Self-Check telemetry, and Agent registry ordering.
- Web 控制台视觉设计审查项已落地：设计 token 现在约束组件色值、阴影、焦点环、按钮尺寸、技术 ID 展示、系统自检指标展示范围和 Agent 注册表顺序。
- Web console UX review follow-up: desktop navigation now keeps readable grouped labels at medium widths, Permission Changes uses one authoritative context bar with non-truncating core selectors, and Capability Governance prioritizes the grant operation area over KPI cards.
- Web 控制台 UX 审查项已落地：桌面中窄屏导航保留分组文字标签，权限变更页收敛为唯一上下文条并保证核心选择器不强制截断，能力治理页把授权操作区提升到 KPI 卡之前。
- Permission package drafts and instance assignments now reject empty or bare `*` subject selectors, so every permission change must bind to an explicit access object.
- 权限包草案和实例授权现在会拒绝空值或裸 `*` 主体选择器，确保每次权限变更都绑定到明确的访问对象。
- Approval resolution now enforces separation of duties and can bind reviewer identity to configured admin identities via `AGENT_HARBOR_ADMIN_IDENTITIES`; reviewers can no longer resolve their own approval requests.
- 审批处理现在强制职责分离，并可通过 `AGENT_HARBOR_ADMIN_IDENTITIES` 将审批人绑定到已认证管理身份；审批人不能处理自己发起的审批请求。
- Web console shell now removes non-functional global search/filter controls and placeholder Prod/Staging/Sandbox switching, keeping admin-key/data-source details inside a compact Connection menu.
- Web 控制台产品外壳现在移除无实际功能的全局搜索/筛选控件和占位式 Prod/Staging/Sandbox 切换，并把管理密钥与数据源状态收进紧凑的“连接设置”菜单。
- MCP upstream requests now advertise both `application/json` and `text/event-stream` so official Streamable HTTP MCP servers can satisfy capability discovery and proxied runtime calls.
- MCP 上游请求现在同时声明 `application/json` 和 `text/event-stream`，官方 Streamable HTTP MCP 服务可以正常响应能力发现和代理运行调用。
- Web console Permission Changes now consumes the new workbench preview and renders a simpler production workflow: top current status, left request form, right process handling, and advanced checks, instead of exposing backend record objects as peer cards.
- Web 控制台权限变更页现在消费新的工作台预览，并呈现更简洁的生产流程：顶部当前状态、左侧申请信息、右侧处理流程和高级检查详情，不再把后端验收对象作为同级卡片铺开。
- Capability Governance now uses the same in-app business picker pattern for MCP targets, capabilities, caller instances, and access objects, keeping raw subject selector expressions behind the advanced path.
- 能力治理现在对 MCP 目标、能力、调用方实例和访问对象使用同一套产品内选择器，原始主体选择器表达式只保留在高级路径。
- The web console shell now splits Tenant Access Profile, Capability Governance, shared presenters, and dropdown keyboard behavior out of `App.tsx`, reducing review risk for future product iterations.
- Web 控制台外壳已将租户访问画像、能力治理、共享展示函数和下拉键盘行为从 `App.tsx` 拆出，降低后续产品迭代的审查风险。
- Web console Permission Changes was redesigned from a status-card dashboard into a step-by-step task workspace inspired by enterprise management workspace: the main surface completes one permission change, while preflight, impact, health, approval queue, and audit records move into advanced checks.
- Web 控制台权限变更页从状态卡片看板重做为分步骤任务工作台，参考 标准 B 端管理台：主界面只服务完成一单权限变更，预检、影响范围、落地状态、待审批请求和审计记录都进入高级检查项。
- Web console Permission Changes now removes the separate product-message card and outer panel wrapper from the primary workspace, so the page opens directly into the permission-request task flow.
- Web 控制台权限变更页现在移除了独立产品主张卡片和外层面板包装，进入页面后直接开始权限变更任务流程。
- Web console Permission Changes now highlights the current step in the five-step flow with `aria-current="step"` and a localized current-step badge, so operators can scan where they are without reading raw identifiers.
- Web 控制台权限变更页现在用 `aria-current="step"` 和本地化“当前”标记高亮五步流程里的当前位置，操作员无需阅读原始 ID 也能判断该做哪一步。
- Renamed the web console's primary workspace and CTAs from package-centric wording to permission-change wording: operators now see **Permission Changes**, **New permission change**, **Submit for approval**, **Permission package template**, and **Request Configuration** so creating a change is not confused with creating a reusable template.
- 将 Web 控制台主工作区和主要操作从“权限包”语义收束为“权限变更”语义：操作员现在看到 **权限变更**、**新建权限变更**、**提交审批**、**权限包模板** 和 **变更配置**，避免把新建变更误解为新建可复用模板。
- Refined the Permission Changes web console into a quieter production-console UI: user-facing go-live summaries, runtime validation results, application health, and readiness summaries now hide raw ids and low-level records behind lightweight details controls, use less technical Chinese wording, and keep the approval journey readable on desktop and mobile.
- 将权限变更 Web 控制台收束为更克制的生产控制台界面：上线摘要、运行验证结果、落地状态和上线就绪状态默认使用用户可读表达，原始 ID 与低层记录折叠到轻量详情入口，中文用词减少技术感，并保证桌面与移动端审批旅程都可扫读。
- Reframed README, roadmap, and the v0.2.0 Permission Changes journey note in English and Simplified Chinese around tenant-first access governance and AI-friendly permission operations instead of generic MCP gateway positioning.
- 将 README、路线图和 v0.2.0 权限包用户旅程说明改为中英双语，并把产品叙事收敛到租户优先访问治理与 AI 友好权限运营，而不是通用 MCP Gateway 定位。

### Fixed

- 2026-07-08: Browser responses now include `Permissions-Policy: camera=(), microphone=(), geolocation=()` so the control plane does not expose unused device/location permissions.
- 2026-07-08：浏览器响应现在会包含 `Permissions-Policy: camera=(), microphone=(), geolocation=()`，控制台不会暴露未使用的设备或位置权限。
- 2026-07-08: HTTPS and trusted HTTPS-proxy responses now include `Strict-Transport-Security: max-age=31536000; includeSubDomains` while plain HTTP development responses stay unchanged.
- 2026-07-08：真实 HTTPS 和可信 HTTPS 代理响应现在会包含 `Strict-Transport-Security: max-age=31536000; includeSubDomains`，普通 HTTP 开发响应保持不变。
- 2026-07-08: All HTTP responses now include `Referrer-Policy: no-referrer` and `X-Frame-Options: DENY` so browser-based consoles do not leak referrers or allow framing.
- 2026-07-08：所有 HTTP 响应现在都会包含 `Referrer-Policy: no-referrer` 和 `X-Frame-Options: DENY`，避免浏览器控制台泄露来源或被嵌入到其他页面。
- 2026-07-08: Sensitive management, data-plane, and console authentication responses now add legacy `Pragma: no-cache` and `Expires: 0` headers alongside `Cache-Control: no-store`.
- 2026-07-08：敏感的管理、数据面和控制台认证响应现在会在 `Cache-Control: no-store` 之外，同时设置兼容旧代理的 `Pragma: no-cache` 和 `Expires: 0`。
- 2026-07-08: Agent-key-protected data-plane responses now set `X-Content-Type-Options: nosniff`, including successful proxied MCP/OpenAPI responses.
- 2026-07-08：Agent Key 保护的数据面响应现在会设置 `X-Content-Type-Options: nosniff`，包括成功代理的 MCP/OpenAPI 响应。
- 2026-07-08: Management MCP JSON-RPC responses now reuse the standard JSON response headers, including `X-Content-Type-Options: nosniff`.
- 2026-07-08：Management MCP JSON-RPC 响应现在复用标准 JSON 响应头，包括 `X-Content-Type-Options: nosniff`。
- 2026-07-08: Agent-key-protected MCP and OpenAPI data-plane responses now set `Cache-Control: no-store` to keep proxied business payloads out of browser and proxy caches.
- 2026-07-08：Agent Key 保护的 MCP 和 OpenAPI 数据面响应现在会设置 `Cache-Control: no-store`，避免代理业务载荷被浏览器或代理缓存。
- 2026-07-08: Management API responses now set `Cache-Control: no-store` so browsers and proxies do not cache permission, approval, or key-management payloads.
- 2026-07-08：管理 API 响应现在会设置 `Cache-Control: no-store`，避免浏览器或代理缓存权限、审批或密钥管理载荷。
- 2026-07-08: JSON success and error responses now set `X-Content-Type-Options: nosniff` so browsers do not MIME-sniff management API responses.
- 2026-07-08：JSON 成功和错误响应现在都会设置 `X-Content-Type-Options: nosniff`，避免浏览器对管理 API 响应做 MIME 嗅探。
- 2026-07-08: The AgentHarbor binary now sets read, write, idle, read-header, and max-header defaults on its HTTP server to reduce slow or idle connection resource pressure.
- 2026-07-08：AgentHarbor 二进制启动的 HTTP Server 现在会设置读、写、空闲连接、读 header 和最大 header 默认限制，降低慢请求或空闲连接长期占用资源的风险。
- 2026-07-08: Management JSON endpoints now reject non-JSON `Content-Type` requests with `UNSUPPORTED_MEDIA_TYPE`, while continuing to accept `application/json` with parameters such as charset.
- 2026-07-08：管理 JSON 接口现在会用 `UNSUPPORTED_MEDIA_TYPE` 拒绝非 JSON `Content-Type` 请求，同时继续接受带 charset 等参数的 `application/json`。
- 2026-07-08: Management JSON endpoints now reject request bodies that contain trailing JSON values or extra non-whitespace content after the first decoded value.
- 2026-07-08：管理 JSON 接口现在会拒绝首个 JSON 值之后仍包含额外 JSON 值或非空白内容的请求体。
- 2026-07-08: Management JSON endpoints now reject request bodies larger than 1 MiB before decoding, returning `PAYLOAD_TOO_LARGE` before oversized console or API writes reach business handlers.
- 2026-07-08：管理 JSON 接口现在会在解码前拒绝超过 1 MiB 的请求体，并返回 `PAYLOAD_TOO_LARGE`，避免过大的控制台或 API 写请求进入业务处理。
- 2026-07-08: Console login rate limiting now caps tracked failed-login clients and evicts the oldest active window when the cap is full, limiting memory growth from distributed failed login attempts.
- 2026-07-08：控制台登录限流现在会限制失败登录来源的跟踪数量；达到上限时淘汰最早到期的活跃窗口，降低分散失败登录导致的内存增长风险。
- 2026-07-08: Console login rate limiting now prunes expired failed-login client windows during new checks and writes, preventing stale entries from accumulating in long-running processes.
- 2026-07-08：控制台登录限流现在会在新的检查和写入时清理已过期的失败登录来源窗口，避免长期运行进程积累陈旧记录。
- 2026-07-08: Browser console cookie sessions now require CSRF protection for future PUT management writes as well as existing POST, PATCH, and DELETE writes.
- 2026-07-08：浏览器控制台 Cookie 会话现在会对未来的 PUT 管理写操作同样要求 CSRF 防护，并继续覆盖已有 POST、PATCH 和 DELETE 写操作。
- Release scenario port-collision failures now print the listener PID and command for occupied API, MCP, and frontend ports, including the Makefile-hosted approval gate and tenant permission center scenario, so unattended `make release-check` runs are easier to recover without guessing which local process is blocking the gate.
- 发布场景遇到 API、MCP 或前端端口冲突时，现在会输出占用监听进程的 PID 和命令，并覆盖 Makefile 内联的审批门禁和租户权限中心场景，便于无人值守的 `make release-check` 失败后快速恢复，而不需要猜测哪个本地进程挡住门禁。
- `make demo` now uses the same port-owner diagnostics as release gates, so first-run evaluators can see the blocking API, MCP, or frontend process instead of a generic port-in-use failure.
- `make demo` 现在复用发布门禁同一套端口占用诊断；首次试用者遇到 API、MCP 或前端端口冲突时，可以直接看到阻塞进程，而不是只看到泛泛的端口占用失败。
- `make demo` now performs port preflight before installing frontend or real-MCP dependencies, so occupied local ports fail fast without wasting first-run time on dependency work.
- `make demo` 现在会先做端口预检，再安装前端或 real-MCP 依赖；本地端口被占用时会快速失败，不再浪费首次试用时间做依赖安装。
- Frontend tooling now supports Node 24 through 26 and the GitHub frontend job verifies both Node 24 and Node 26, reducing local engine warning noise without making untested runtime claims.
- 前端工具链现在支持 Node 24 到 26，GitHub 前端任务会同时验证 Node 24 和 Node 26，减少本地 engine warning 噪音，同时不做未经测试的运行时承诺。
- Scoped tenant-permission-center capability summaries now avoid hydrating out-of-scope target and capability names from stale or dirty entitlement references.
- 范围化管理员查看租户权限中心时，如果历史或脏授权引用了范围外目标或能力，能力摘要不再展开这些目标和能力名称。
- Scoped access-profile, permission-application impact, and permission-application health responses now avoid hydrating out-of-scope Agent or capability details from stale or dirty references, while keeping the underlying records unchanged.
- 范围化管理员读取访问画像、权限变更影响分析和落地健康状态时，如果历史或脏引用指向范围外 Agent 或能力，响应不再展开这些对象详情，同时不修改底层记录。
- Scoped administrators can no longer use production readiness or report queries with an in-scope tenant/workspace but an out-of-scope caller or target; those reads now fail before draft, profile, runtime, or application metadata is expanded.
- 范围化管理员现在不能再用合法租户/工作区搭配范围外调用方或目标查询上线状态或报告；系统会在草稿、画像、运行和落地元数据展开前直接拒绝。
- Web console production journey smoke gate now explicitly cleans up its API, MCP, and frontend test servers after completion, preventing `make release-check` from hanging on local service processes.
- Web 控制台生产旅程 smoke 门禁现在会在完成后显式清理 API、MCP 和前端测试服务，避免 `make release-check` 因本地服务进程残留而挂起。
- Getting Started no longer treats fallback sample tenants, Agents, capabilities, grants, traces, or reports as completed setup progress; sample mode now shows one page-level read-only notice and keeps the real first step focused on connecting the backend API.
- 开始使用页不再把回退示例租户、Agent、能力、授权、运行记录或记录算作已完成配置；示例模式现在只显示一条页面级只读提示，并把真实第一步聚焦在连接后端 API。
- Permission Changes result messages now store translation keys and parameters instead of rendered strings, so approval, apply, and report-export feedback follows the active UI language after switching between English and Simplified Chinese.
- 权限变更结果提示现在存储翻译 key 和参数，而不是已渲染字符串；在中英文之间切换界面语言后，审批、应用和导出验收报告反馈会跟随当前语言刷新。
- Withdrawn permission approval requests no longer remain usable for apply/preflight; only pending, unconsumed, unexpired requests owned by the original requester can be withdrawn.
- 已撤回的权限审批请求不再可用于应用或预检；只有原申请人名下仍待审批、未消费、未过期的请求才能撤回。
- The Permission Changes to Access Profile handoff now carries readable tenant, workspace, caller, target, capability, and subject context, so the Access Profile workspace no longer falls back to raw tenant ids before profile data loads.
- 权限变更跳转到权限画像时现在会带入可读的租户、工作区、调用方、目标、能力和主体上下文，画像数据加载前不再回退显示原始租户 ID。
- Permission Changes runtime validation now uses an isolated validation draft, approval request, and access-profile record state, so running validation no longer overwrites the operator's edited request, tenant/workspace context, or access-profile filters.
- 权限变更运行验证现在使用独立的验证草案、审批请求和访问画像验收状态，执行验证不再覆盖操作员正在编辑的申请、租户/工作区上下文或访问画像筛选。
- Permission Changes now blocks blank approval requests, duplicate pending approval submissions, double-click submission races, and the follow-up approve/reject click that can be generated when the submit button changes state under the pointer.
- 权限变更现在会拦截空申请、已有待审批申请的重复提交、双击提交并发，以及提交按钮状态切换时同一次双击可能误触发的批准/拒绝动作。
- Localized web-console error fallbacks now use the active UI language instead of leaking English catch-block text into Simplified Chinese sessions.
- Web 控制台错误兜底文案现在按当前界面语言展示，不再在中文会话中泄漏英文 catch 文案。
- The main navigation now exposes `aria-current="page"`, custom dropdowns support keyboard movement and labelled combobox semantics, and the five-step permission-change flow has executable state tests.
- 主导航现在暴露 `aria-current="page"`；自定义下拉支持键盘移动和带标签的 combobox 语义；五步权限变更流程也补上了可执行状态测试。
- Removed stale demo-era CSS selectors for old permission package grids, approval checks, and access toolbars.
- 移除了旧 Demo 时代遗留的权限包网格、审批检查和访问工具栏死样式选择器。

## [0.1.0] - 2026-06-03

### Added

- Apache License 2.0 for open-source use.
- Public security policy for vulnerability reporting, supported versions, security scope, and disclosure handling.
- Product-oriented README covering AgentHarbor's tenant-first access control model, local setup, runtime configuration, API overview, policy semantics, and project docs.
- Local `.env.example` configuration template.
- Public roadmap for near-term and future product direction.
- Developer-preview core journey scenario with a dependency-free mock MCP server.
- Development-only `AGENT_HARBOR_ALLOW_PRIVATE_UPSTREAMS` switch for local loopback/private upstream evaluation.
- English and Simplified Chinese labels for the web console's core tenant access and runtime records journey.
- Distinct web console workspaces for each primary navigation item so Cockpit, Registry, Routes, Policies, Capabilities, Access, Traces, and Go-Live Acceptance no longer collapse into the same view.
- Web console Core Journey Workbench that creates a fresh tenant tree, MCP target, scoped grant chain, allowed/denied runtime records, and tenant access profile through real APIs.
- `make mock-mcp` for keeping the dependency-free mock MCP server running during browser-based console evaluation.
- `make demo` for one-command local first-run evaluation of the API, mock MCP server, and web console.
- Core Journey Workbench preflight checks for API and Mock MCP readiness plus non-destructive demo session reset.

### Changed

- Reframed project documentation from internal development history to public open-source project documentation.
- Renamed the frontend package to `@agent-harbor/web-console`.
- Updated visible frontend title and brand copy to `AgentHarbor Control Plane`.
- Updated contribution, review, issue, PR, and release wording to use public project and scenario-script terminology.
- Renamed local smoke scripts to scenario naming.
- Renamed PostgreSQL migration files to stable schema-area filenames.
- Rewrote the frontend design reference as public console design guidance.
- Updated console metrics so live runtime records is shown from real allowed/denied traces instead of sample report runs.
- Added a visible web console language toggle that persists the operator's local preference.
- Expanded Simplified Chinese coverage for operator forms, tables, buttons, states, validation hints, and empty states in the web console.

### Fixed

- Prevented the Tenant Permission Console from blanking when access-profile collection fields are returned as `null`.
- Added accessible names and titles to icon-only primary navigation buttons.
- Made root-level frontend test/build targets install pinned frontend dependencies so `make check` works in a fresh clone.
- Made `make demo` install pinned frontend dependencies before starting the web console so a fresh clone can run the first browser evaluation without a separate install step.

### Removed

- Removed the outdated stacked PR runbook from public engineering docs.
- Removed internal planning and agent execution documents from public docs.
