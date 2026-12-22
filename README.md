# AgentHarbor

AgentHarbor is a tenant-first access governance and permission operations platform for AI agents, MCP tools, OpenAPI services, and governed data access.

AgentHarbor 是面向 AI Agent、MCP 工具、OpenAPI 服务和受治理数据访问的租户优先权限治理与权限运营平台。

It helps platform, security, and tenant operations teams answer one production question: which tenant, workspace, caller instance, and subject can access which tool or data scope, why, and with what approval record.

它帮助平台、安全和租户运营团队回答一个生产问题：哪个租户、工作区、调用方实例和主体可以访问哪些工具或数据范围，为什么可以访问，以及对应的审批和审计记录是什么。

## Quick Start: first stdio audit

From a checkout with Go and Python 3:

```sh
make scenario-stdio-audit
```

A disposable client profile runs two sample tools through the actual wrapper: one
allowed and one denied. The script syncs both audit records, explains the denial
with `harbor why`, checks that replay does not create duplicates, and verifies
config restoration. It does not touch your existing clients or deployments.

## Positioning

AgentHarbor supports MCP gateway capabilities, but it is not positioned as another generic MCP gateway. MCP servers are one governed target type. The product identity is tenant-first access governance, AI-friendly permission operations, and audit-ready runtime enforcement across MCP tools, APIs, agents, and data systems.

AgentHarbor 支持 MCP 网关能力，但不把自己定位成另一个通用 MCP Gateway。MCP Server 只是被治理的目标类型之一。AgentHarbor 的产品身份是租户优先的访问治理、面向 AI 的权限运营，以及覆盖 MCP 工具、API、Agent 和数据系统的可审计运行时控制。

## Key Messages

- **Clear tenant boundaries / 租户边界清楚**: three-level tenants, workspaces, and caller instances jointly decide which data an agent can access.
- **Controlled permission changes / 权限变更可控**: administrators use permission packages to request access, and risky capabilities require approval before they are applied.
- **Clear go-live status / 上线状态清楚**: runtime allow/deny traces, tenant access profiles, and audit events support go-live decisions.
- **Bounded access handoff / 接入交付有边界**: ready applications produce copyable configuration, prompt guidance, one-time short-lived tokens, revocation, and audit references without expanding live authorization.

## Project Status

AgentHarbor is at v0.6.2: the redesigned dual-surface console, notification phases, and per-holder views. It keeps developer-preview positioning — ready for local evaluation, design feedback, and early integration work; deployment-style handoffs must pass the documented production preflight before any production traffic.

AgentHarbor 当前版本为 v0.6.2：重设计双面控制台、通知阶段与持有者视图。仍保持开发者预览定位——适合本地评估、设计反馈和早期集成；部署式交付必须先通过文档化的生产预检，再承载生产流量。

Open-source timing is intentionally secondary to production hardening. Before any release-readiness claim, the current standard is that the safety baseline, release checks, and primary Permission Changes journey all pass from a fresh local checkout.

开源节奏会服从生产可用性。任何发布就绪声明之前，都必须确保安全基线、发布检查和核心权限包用户旅程能在全新本地检出中通过。

## Local stdio wrapping

Build `cmd/harbor` and `cmd/harbor-wrap`, then wrap a configured stdio MCP server:

```bash
harbor wrap add --wrap-bin /absolute/path/to/harbor-wrap --policy /absolute/path/to/harbor.yaml claude-code node_repl
harbor audit --local
harbor why --local <trace-id>
harbor review --local
harbor wrap remove claude-code node_repl
```

Flags precede the client and server names. The default policy is `~/.harbor/harbor.yaml`; a missing policy starts in open mode, so review and tighten it before relying on restrictions. Existing multi-workspace policies require the agent and target to be declared in the same intended workspace before wrapping. The client always receives the selected absolute policy path. To sync this wrapper’s audit to the server, pass `--agent-id ID --target-id ID` before the client and server names. Use the registered IDs, already declared together in an existing local policy; the local client and server names remain unchanged. See [audit sync setup](docs/engineering/wrapper-audit-sync.md).

Recovery records live separately in `~/.harbor/wrap-state.json` (`--state` overrides it; never reuse import state). Config, backup and recovery files may contain credentials and are written owner-only. `remove` refuses to overwrite an entry edited since installation. It restores the client entry, not policy declarations. Restart the client after either operation.

File replacements are atomic individually, not across all files. Ordinary write failures roll back; after a crash, retain recovery state and inspect any `.harbor-lock` files before removing stale locks. With no other wrap command running and unchanged client entries, `wrap remove` can reconcile an interrupted install/removal. Do not delete recovery records or force an edited entry back to old values. Close external config editors during these operations; lock files coordinate wrap commands, not arbitrary external writers.

## Architecture / 技术图谱

One Go binary serves three planes — management REST, Management MCP, and the governed data-plane proxy — backed by an in-memory (default) or PostgreSQL store, with a Vite + React dual-surface console on top. The full component map, domain model, authentication surfaces, and verification topology live in [docs/engineering/architecture.md](docs/engineering/architecture.md).

单个 Go 二进制承载三个面——管理 REST、管理 MCP 和受治理的数据面代理——底层默认使用内存存储、可选 PostgreSQL,上层是 Vite + React 双面控制台。完整组件图、领域模型、认证面和验证拓扑见 [docs/engineering/architecture.md](docs/engineering/architecture.md)。

Core grant chain:

```text
Tenant
  -> Agent or target service
  -> MCP/OpenAPI capability
  -> Tenant entitlement
  -> Workspace assignment
  -> Caller instance assignment
  -> Runtime decision and trace records
```

The tenant is the primary control boundary; `dataScopes` narrow layer by layer and runtime decisions record the effective inherited scope. Management APIs require admin authentication (`AGENT_HARBOR_ADMIN_KEY` shared key, `AGENT_HARBOR_ADMIN_IDENTITIES` named roles, or a console session); the data plane uses short-lived Agent Keys plus optional `X-AgentHarbor-Subject-Id`. Day-to-day administrators are managed identities created in the console (keys shown once, rotation and disable act as immediate containment); bootstrap env identities stay read-only break-glass. Non-platform identities can additionally be bound to owned caller agents (`ownedAgentIds`), narrowing their user surface server-side (`403 HOLDER_SCOPE_DENIED`). Security headers, body limits, credential encryption, and production preflight rules are summarized in the [architecture doc](docs/engineering/architecture.md) and enforced by `make production-hardening`.

租户是主控制边界;`dataScopes` 逐层收敛,运行时决策记录最终生效的范围。管理 API 要求管理员认证(`AGENT_HARBOR_ADMIN_KEY` 共享密钥、`AGENT_HARBOR_ADMIN_IDENTITIES` 具名角色或控制台会话);数据面使用短期 Agent Key 和可选的 `X-AgentHarbor-Subject-Id`。日常管理员建议使用控制台内创建的托管身份(密钥只展示一次,轮换和禁用即可即时止损);环境变量引导身份保持只读 break-glass。非平台身份还可以绑定持有的调用方(`ownedAgentIds`),在服务端收窄其用户面(`403 HOLDER_SCOPE_DENIED`)。安全响应头、请求体限制、凭据加密和生产预检规则摘录见[架构文档](docs/engineering/architecture.md),由 `make production-hardening` 强制验证。

## Web console demo

### Offline approval loop / 离线验证授权闭环

Run this from the repository root with Go matching `go.mod`, cached Go modules, Node 24–26 and `scripts/real-mcp/node_modules` already present.

```bash
make approval-loop
```

The test uses a fresh in-memory API router, temporary requester and reviewer identities, and the official MCP SDK demo on a random loopback port. It runs without installing packages or starting the console. Missing dependencies fail the check. The SDK returns a synthetic ticket receipt. The test leaves existing demos untouched and discards its own data on exit.

在仓库根目录运行上面的命令即可。需要已有的 Go 工具链与模块缓存、Node 24–26 和 `scripts/real-mcp/node_modules`。测试使用独立内存库和临时身份，在本机随机端口启动 SDK 服务。无需启动前端，也不会向已有控制台写入数据。

| Check / 验证项 | Expected output / 预期结果 |
| --- | --- |
| Pending or approved before apply / 待审批、已批准但未应用 | `pending` and `before-apply` → HTTP 403, `upstream=0` |
| Apply once / 应用授权后更新工单 | `granted` → HTTP 200, `upstream=1`, `source=real-mcp-sdk`, `ticket=T-1000 status=triaged updated=true` |
| Export, sibling tenant, same key after revocation / 越权导出、同级租户、撤销后用原密钥重试 | `unassigned`, `other-tenant`, `revoked` → HTTP 403, `upstream=0` |
| Tenant admin and catalog / 租户管理与工具可见性 | `west admin` sees only its own trace and cannot revoke east's assignment. 停用前仅可见 `update_ticket`，停用后 `tools/list=[]`。 |
| Audit / 审计 | One trace per call and four linked management events / 每次调用一条追踪，关联申请、审批、应用和停用四条管理事件 |

Look for `audit verified` and `PASS`. Regular Go tests use a local fixture. This check covers the in-memory grant chain only.

看到 `audit verified` 和 `PASS` 即完成验证。SDK 使用虚构工单，结果仅适用于本地演示，不能证明生产环境安全。

### Browser interactions and API replay / 浏览器交互与 API 重放

With the prerequisites above, `frontend/node_modules`, a locally resolvable `playwright` module and its WebKit browser already present, run this from the repository root.

```bash
make approval-browser
```

If needed, set `NODE_PATH` to the existing directory containing the `playwright` package and `WEBKIT_EXECUTABLE_PATH` to the installed Playwright WebKit launcher. The check never installs dependencies. It builds the UI in a temporary directory, runs a fresh memory API, SDK and console on random `127.0.0.1` ports, and cleans up its own services. Look for `PASS browser approval journey`.

若本机使用全局 Playwright，可在命令前指定 `NODE_PATH`（包含该包的目录）和 `WEBKIT_EXECUTABLE_PATH`（已安装的 WebKit 启动文件）。此命令不安装依赖，不复用已有演示。页面按钮会真实调用工具，请只用隔离测试目标。测试结束后临时实例及数据会清理。

| Step / 步骤 | What the check does / 实际验证 |
| --- | --- |
| UI · 租户与组织 → 资源管理 | Create `root` with sibling tenants `east` and `west`. 在 `ws-support` 下为两个子租户各注册一个本地调用方，在 `root` 注册临时 SDK 目标。填写租户 ID，并在编辑中把草稿改为启用。 |
| UI · 工具能力 → 申请权限 | Refresh the target and classify three tools as `support`. 用 **Support ticket triage** 为 East caller 申请 `update_ticket`，主体填 `user:support-*`，区域填 `us-east`。 |
| UI · 变更审批 → 申请权限 | Self-approval is disabled. 在独立审批人会话中批准，申请人返回原申请点 **应用**。**访问查询** 在待审批、已批准但未应用时均显示拒绝，应用后东侧允许、西侧拒绝。查询只解释决策。 |
| UI · 我的上线 → 执行运行验证 | The browser sends three real gateway requests. `tools/list` 仅列出 `update_ticket`，导出 `export_contracts` 返回 403，更新返回 200。测试读取网络响应，核对 SDK 的虚构工单 `T-1000`、状态 `triaged` 和临时密钥撤销结果。 |
| UI + API · 工具能力 → 管理 → 停用 | The console revokes its probe key and has no same-key replay control. 在资源管理另发两把短期密钥。脚本用 API 重放同一更新请求，东侧 200、西侧 403。页面仅停用 East caller 的实例授权，再查决策为拒绝。用原东侧密钥重放返回 403，最后用 API 撤销两把密钥。 |
| UI · 运行审计 → 详情 | Filter traces by `user:support-example`. 在结构化记录中以 `runId`、能力 ID 和授权链 ID 核对六条追踪，拒绝调用的上游尝试为零。按申请、审批、应用和停用四条管理事件核对操作人和资源 ID。独立的 `west` 管理员会话只看到本租户的拒绝追踪。 |

This local check combines WebKit gestures and direct API replays. It makes no claims about production security. 本地验证未覆盖持久化、真实业务写入或其他浏览器。

### Browser demo / 浏览器演示

This separate command runs dependency installation. 离线验证请使用上面的 `make approval-loop` 或 `make approval-browser`。下方演示命令会安装依赖。

Use the repository toolchain pins (Go from `go.mod`; Node from `.node-version`, 24–26; frontend pnpm from `frontend/package.json`).

```bash
make demo
```

Then open `http://127.0.0.1:5174/`. The demo starts the API (`:9090`, explicit unauthenticated development mode), the official MCP TypeScript SDK demo service (`:8787/mcp`), and the web console (`:5174`) together. `Ctrl+C` stops all demo services. If ports are busy, set `AGENT_HARBOR_DEMO_API_PORT`, `AGENT_HARBOR_DEMO_FRONTEND_PORT`, and `MOCK_MCP_PORT`; the script wires the frontend API base and local browser CORS automatically.

Choose **Open workbench** for access requests or **Open console** for approvals and audit. In the unauthenticated demo, switching views does not separate identities. The console reads `VITE_API_BASE` (default `http://127.0.0.1:9090`). If the API is unavailable, the console shows a read-only sample preview.

For manual troubleshooting, run `AGENT_HARBOR_ADDR=127.0.0.1:9090 AGENT_HARBOR_ALLOW_UNAUTHENTICATED_ADMIN=true AGENT_HARBOR_ALLOW_PRIVATE_UPSTREAMS=true make run`, `make real-mcp`, and `cd frontend && pnpm install && pnpm dev` in separate terminals.

## Verify

```bash
make check                    # backend + frontend + static wiring (fast daily gate)
make release-check            # uncached Go tests + all release scenario gates
make production-hardening     # conservative runtime defaults baseline
make evaluation-readiness     # external-evaluator pack (walkthrough, snapshot, feedback log)
```

`make release-check` includes the production safety baseline, the approval-required permission package journey, the browser-facing AI-admin journey, scoped-admin tenant boundary, managed-admin lifecycle, tenant permission center, and web-console production journey gates. See [docs/engineering/release-checklist.md](docs/engineering/release-checklist.md) for the full checklist.

## Core Journey

The most important workflow as a scriptable regression check — tenant tree, MCP target, tool discovery, capability approval, grant chain, allowed/denied calls, access profile, and audit records:

Terminal 1:

```bash
AGENT_HARBOR_ADDR=127.0.0.1:9090 AGENT_HARBOR_ALLOW_UNAUTHENTICATED_ADMIN=true AGENT_HARBOR_ALLOW_PRIVATE_UPSTREAMS=true make run
```

Terminal 2:

```bash
make core-journey
```

The scenario starts the dependency-free mock MCP server automatically. `AGENT_HARBOR_ALLOW_PRIVATE_UPSTREAMS` is required only for local loopback/private upstreams and must not be enabled in production. All scenario scripts (`make scenario-all`, approval journeys, `MCP_SERVER_MODE=real`, shared-admin-key mode, public-endpoint MCP scenarios) are documented inline in `scripts/` and run the same journeys as executable gates.

## Try the Permission Changes Console

Choose **Open workbench → Getting started** for the setup checklist. Use **Open console** to configure tenants, callers and MCP targets.

选择 **进入工作台 → 开始使用** 查看接入清单。选择 **进入控制台** 配置租户、调用方和 MCP 目标。

### What this validates

The broader v0.2.0 permission-change evaluation includes these checks.

1. Create a three-level tenant tree, a caller, and an MCP target.
2. Discover read, write, and export tools from the target.
3. Start from the **Support ticket triage** permission package template.
4. Create, withdraw, recreate, and approve scoped approval requests.
5. Run read-only apply preflight, apply with `approvalRequestId`, and verify allowed and denied MCP calls.
6. Review access profile, application health, impact, trace, audit, status-check records, and the production acceptance report.

The UI is intentionally task-first. It asks who needs access, which permission package template should apply, whether approval is required, and what the next safe action is. Technical IDs and subject selectors stay in **Technical overrides**; go-live proof stays in **Acceptance Details**. The status-check and status APIs return stable `nextActionCode` values so the UI and admin agents can localize next actions without parsing English text.

### 这会验证什么

权限变更控制台用于验证 v0.2.0 的审批型权限变更主旅程:

1. 创建三级租户树、调用方和 MCP 目标。
2. 从目标服务发现读、写、导出工具。
3. 基于 **客服工单处理包** 权限包模板发起变更。
4. 创建、撤回、重新创建并批准匹配的审批请求。
5. 执行只读应用前预检，携带 `approvalRequestId` 应用权限，并验证允许/拒绝 MCP 调用。
6. 复核访问画像、落地状态、影响范围、追踪、审计、状态检查记录和上线状态报告。

界面默认服务一个任务: 谁需要访问、使用哪个权限包模板、是否需要审批、下一步做什么。技术 ID 和主体选择器收进 **技术覆盖**，上线检查收进 **验收明细**。状态检查和状态报告返回稳定的 `nextActionCode`，便于 UI 和管理 Agent 本地化下一步动作。

### Run it locally

```bash
make demo
```

1. Start the local demo stack with `make demo`.
2. Open `http://127.0.0.1:5174/`. In the admin console, register the local target `http://127.0.0.1:8787/mcp` and discover its tools.
3. Submit **Request access** (`#user/apply`), approve under **Change approvals** (`#admin/approvals`), then return to the request and select **Apply**. Check **Runtime audit** (`#admin/traces`) after a tool call.
4. Confirm **Status Check** reaches ready and **Application Health** shows a healthy row.
5. Export the production acceptance JSON.
6. Open **Review impact** or **Rehearse drift** when you want to inspect read-only impact or drift blockers.

### 本地运行

1. 启动本地演示环境: `make demo`。
2. 打开 `http://127.0.0.1:5174/`。在管理控制台登记本地目标 `http://127.0.0.1:8787/mcp` 并发现工具。
3. 在 **申请权限**（`#user/apply`）提交申请，到 **变更审批**（`#admin/approvals`）批准，再回到申请页点 **应用**。调用工具后到 **运行审计**（`#admin/traces`）核对记录。
4. 确认 **Status Check / 状态检查** 达到可上线，并确认 **Application Health / 落地状态** 出现正常应用行。
5. 导出上线状态 JSON。
6. 需要复核影响或演练漂移时，再打开 **Review impact / 查看影响** 或 **Rehearse drift / 演练漂移**。

Use the CLI scenario `make approval-loop` for the isolated SDK check or `make approval-browser` for browser interactions and API replays. For the broader readiness and acceptance report scenario, `make scenario-permission-package-approval` starts its own API and Python mock by default. Setting `BASE_URL` targets an existing API and writes test data there. The broader scenario's `MCP_SERVER_MODE=real` startup can install dependencies.

## Runtime Configuration

Use [.env.example](.env.example) as the template — it documents every variable with production-mode validation rules. Summary:

| Variable | Purpose |
| --- | --- |
| `AGENT_HARBOR_ADDR` | API listen address (default `:9090`). |
| `AGENT_HARBOR_DEPLOYMENT_MODE` | `production` enables deployment preflight and blocks development-only flags/weak configs. 生产模式启用部署预检。 |
| `AGENT_HARBOR_ADMIN_KEY` | Shared management API key (production: ≥16 chars, weak values rejected). 共享管理密钥。 |
| `AGENT_HARBOR_ADMIN_IDENTITIES` | Named admin identities with optional role/tenant/workspace scope. 具名管理身份,支持角色与租户/工作区范围。 |
| `AGENT_HARBOR_SESSION_SECRET` | Console session signing key (production: required, ≥32 chars). 控制台会话签名密钥,生产必填。 |
| `AGENT_HARBOR_ALLOW_UNAUTHENTICATED_ADMIN` | Development-only unauthenticated management bypass. 仅限开发。 |
| `AGENT_HARBOR_ALLOW_PRIVATE_UPSTREAMS` | Development-only loopback/private upstream targets. 仅限开发。 |
| `AGENT_HARBOR_APPROVAL_REVIEWERS` | Approval reviewer routing (`reviewer=tenantId/workspaceId`). 审批人路由。 |
| `AGENT_HARBOR_CORS_ORIGINS` | Explicit browser origins (production allowlist). 浏览器来源白名单。 |
| `AGENT_HARBOR_DATABASE_URL` | PostgreSQL connection string (production: required). PostgreSQL 连接串,生产必填。 |
| `AGENT_HARBOR_CREDENTIAL_KEY` | 32-byte key encrypting persisted agent credentials (required with PostgreSQL). 凭据加密密钥。 |
| `AGENT_HARBOR_TEST_DATABASE_URL` | PostgreSQL connection string for integration tests. 集成测试用连接串。 |
| `VITE_API_BASE` | Frontend API base URL. |

PostgreSQL example:

```bash
export AGENT_HARBOR_CREDENTIAL_KEY="$(openssl rand -base64 32)"
AGENT_HARBOR_DATABASE_URL='postgres://agent_harbor:agent_harbor@127.0.0.1:5432/agent_harbor?sslmode=disable' \
  go run ./cmd/agent-harbor
```

## API and Semantics

Full endpoint reference (management, data plane, audit/traces/metrics, target probe): [docs/engineering/api-reference.md](docs/engineering/api-reference.md). Grant-chain, route-policy, data-scope, and permission-package lifecycle semantics: [docs/engineering/architecture.md](docs/engineering/architecture.md).

完整端点参考见 [docs/engineering/api-reference.md](docs/engineering/api-reference.md);授权链、路由策略、数据范围与权限包生命周期语义见 [docs/engineering/architecture.md](docs/engineering/architecture.md)。

## Project Docs

- [docs/engineering/architecture.md](docs/engineering/architecture.md): technical map / 技术图谱.
- [docs/engineering/api-reference.md](docs/engineering/api-reference.md): endpoint reference.
- [CONTRIBUTING.md](CONTRIBUTING.md): contribution workflow and verification expectations.
- [SECURITY.md](SECURITY.md): private vulnerability reporting and security handling.
- [.env.example](.env.example): local configuration template.
- [ROADMAP.md](ROADMAP.md): public product and contribution direction.
- [CHANGELOG.md](CHANGELOG.md): public release notes and notable changes.
- [docs/engineering/](docs/engineering): release, review, dependency, and engineering workflow references.
- [docs/product/](docs/product): PRDs, journey notes, and the external evaluation archive.

## License

AgentHarbor is released under the [Apache License 2.0](LICENSE).

## Wrapper audit synchronization

For local stdio MCP tools, see [wrapper audit sync](docs/engineering/wrapper-audit-sync.md): `harbor-wrap` records locally and `harbor sync` imports retained records into the shared timeline. PostgreSQL is required for durable server storage.
