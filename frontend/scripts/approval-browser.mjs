// Local-only browser regression. No shared API, shell credentials, persistent browser profile or package installer.
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { randomBytes } from "node:crypto";
import { once } from "node:events";
import { existsSync, mkdtempSync, rmSync } from "node:fs";
import { createRequire } from "node:module";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { createInterface } from "node:readline";
import { setTimeout as delay } from "node:timers/promises";
import { build, preview } from "vite";
import { exerciseConsole } from "./approval-console.mjs";

const host = "127.0.0.1";
const origin = (port) => `http://${host}:${port}`;
const frontend = resolve(import.meta.dirname, "..");
const root = resolve(frontend, "..");
const temp = mkdtempSync(join(tmpdir(), "harbor-browser-"));
const children = [];
let browser;
let web;

function start(file, args, env) {
  const child = spawn(file, args, {
    cwd: temp, env: { HOME: temp, TMPDIR: temp, ...env }, stdio: ["ignore", "pipe", "ignore"],
  });
  children.push(child);
  return child;
}

async function main() {
  const require = createRequire(import.meta.url);
  try {
    require.resolve("playwright");
  } catch {
    throw Error("Playwright unavailable. Set NODE_PATH to an existing module directory containing playwright.");
  }
  const { webkit } = require("playwright");
  const executablePath = process.env.WEBKIT_EXECUTABLE_PATH || webkit.executablePath();
  assert.ok(existsSync(executablePath), "No local WebKit. Set WEBKIT_EXECUTABLE_PATH to an installed executable.");
  browser = await webkit.launch({ executablePath, headless: true });
  console.log("WebKit", browser.version());
  const binary = join(temp, "agent-harbor");
  execFileSync(process.env.GO_BINARY || "go", ["build", "-mod=readonly", "-buildvcs=false", "-o", binary, "./cmd/agent-harbor"], {
    cwd: root, env: { ...process.env, GOENV: "off", GOWORK: "off", GOPROXY: "off", GOSUMDB: "off", GOTOOLCHAIN: "local" },
  });
  const sdk = start(process.execPath, [join(root, "scripts/real-mcp/server.mjs")], { REAL_MCP_HOST: host, REAL_MCP_PORT: "0" });
  const lines = createInterface({ input: sdk.stdout });
  const [ready] = await Promise.race([
    once(lines, "line", { signal: AbortSignal.timeout(10000) }),
    once(sdk, "exit").then(() => { throw Error("Local SDK exited. Check scripts/real-mcp/node_modules."); }),
  ]);
  const endpoint = ready.match(/http:\/\/127\.0\.0\.1:\d+\/mcp$/)?.[0];
  assert.ok(endpoint, "Expected a loopback SDK endpoint");

  // Reserve the API port during the build. The API must bind it itself before any login.
  const reservation = createServer().listen(0, host).unref();
  await once(reservation, "listening");
  const address = host + ":" + reservation.address().port;
  const api = "http://" + address;
  process.env.VITE_API_BASE = api;
  const dir = join(temp, "web");
  const config = {
    root: frontend, configLoader: "runner", envDir: false, cacheDir: join(temp, "cache"),
    logLevel: "error", build: { outDir: dir },
  };
  await build(config);
  web = await preview({ ...config, configFile: false, root: dir, preview: { host, port: 0, strictPort: true, open: false } });
  const site = origin(web.httpServer.address().port);
  const requester = randomBytes(24).toString("hex");
  const reviewer = randomBytes(24).toString("hex");
  const westAdmin = randomBytes(24).toString("hex");
  await new Promise((done) => reservation.close(done));
  const server = start(binary, [], {
    AGENT_HARBOR_ADDR: address,
    AGENT_HARBOR_CORS_ORIGINS: site,
    AGENT_HARBOR_ADMIN_IDENTITIES: [
      `requester=${requester}`, `reviewer=${reviewer}|role=security_reviewer|tenant=root`,
      `west-admin=${westAdmin}|role=tenant_admin|tenant=west`,
    ].join(";"),
    AGENT_HARBOR_ALLOW_PRIVATE_UPSTREAMS: "true",
  });
  for (let i = 0; i < 100; i++) {
    assert.equal(server.exitCode, null, "Temporary API exited");
    if (await fetch(api + "/healthz", { redirect: "error", signal: AbortSignal.timeout(500) }).then(r => r.ok, () => false)) break;
    await delay(50);
    if (i === 99) throw Error("Temporary API did not start");
  }
  // Only the gateway should talk to the SDK. Block even a direct browser call to it.
  const origins = new Set([site, api]);
  const errors = [];
  async function openPage() {
    const context = await browser.newContext({ locale: "zh-CN", viewport: { width: 1440, height: 1000 }, serviceWorkers: "block" });
    await context.route("**/*", route => {
      if (origins.has(new URL(route.request().url()).origin)) return route.continue();
      errors.push("unexpected network origin");
      return route.abort();
    });
    const page = await context.newPage();
    page.setDefaultTimeout(10000);
    page.on("pageerror", () => errors.push("browser exception"));
    return page;
  }
  await exerciseConsole({ openPage, site, api, endpoint, requester, reviewer, westAdmin });
  assert.deepEqual(errors, [], `browser errors: ${errors.join(", ")}`);
  console.log("PASS browser approval journey");
}

try {
  await main();
} catch (error) {
  // Never include full browser call logs, response bodies, credentials or cookies.
  const location = error.stack?.match(/approval-(?:console|browser)\.mjs:\d+/)?.[0] || "approval-browser";
  console.error(location, error.message.split("\n")[0].replace(/ah(?:adm)?_[\w-]{12,}|[a-f0-9]{32,}/gi, "[redacted]"));
  process.exitCode = 1;
} finally {
  await browser?.close();
  await web?.close();
  for (const child of children.reverse()) {
    if (child.exitCode === null && !child.signalCode) {
      const stopped = once(child, "exit");
      child.kill("SIGTERM");
      await stopped;
    }
  }
  rmSync(temp, { recursive: true, force: true });
}
