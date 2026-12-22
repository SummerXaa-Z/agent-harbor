import { act, renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { requiredManagementMcpToolNames } from "../../src/connectionDiagnostics";
import { useConnectionDiagnostics } from "../../src/hooks/useConnectionDiagnostics";
import type { TargetProbeResult } from "../../src/types";

const {
  checkApiHealth,
  checkMockMcpHealth,
  fetchConsoleSession,
  fetchManagementMcpToolsCatalog,
  probeTarget,
} = vi.hoisted(() => ({
  checkApiHealth: vi.fn(),
  checkMockMcpHealth: vi.fn(),
  fetchConsoleSession: vi.fn(),
  fetchManagementMcpToolsCatalog: vi.fn(),
  probeTarget: vi.fn(),
}));

vi.mock("../../src/api", () => ({
  checkApiHealth,
  checkMockMcpHealth,
  fetchConsoleSession,
  fetchManagementMcpToolsCatalog,
  probeTarget,
}));

const validCatalog = {
  metadataVersion: 4,
  tools: requiredManagementMcpToolNames.map((name) => ({
    access: { requiredRole: "authenticated_admin", reviewerBound: false, scopeBoundary: "requested_scope" },
    execution: { confirmationRequired: false, idempotency: "safe_repeat" },
    inputSchema: { type: "object", properties: {}, required: [] },
    lifecycle: { status: "active" },
    name,
    safety: { approvalMode: "none", mutatesState: false, operationType: "read", readOnly: true },
  })),
};

function probeResult(overrides: Partial<TargetProbeResult> = {}): TargetProbeResult {
  return {
    checkedAt: "2026-12-17T00:00:00Z",
    durationMs: 12,
    endpoint: "http://127.0.0.1:18787/mcp",
    httpStatus: 200,
    status: "ok",
    targetId: "tgt-1",
    toolCount: 3,
    ...overrides,
  };
}

beforeEach(() => {
  vi.resetAllMocks();
  fetchConsoleSession.mockResolvedValue({ actor: "requester", authenticated: true, requiresLogin: true });
  checkApiHealth.mockResolvedValue({ status: "ok", message: "ok" });
  fetchManagementMcpToolsCatalog.mockResolvedValue(validCatalog);
  probeTarget.mockResolvedValue(probeResult());
});

describe("useConnectionDiagnostics", () => {
  it("probes the selected MCP target through the gateway without direct browser MCP fetches", async () => {
    const { result } = renderHook(() => useConnectionDiagnostics({
      liveDataLoaded: true,
      loadError: "",
      probeSupported: true,
      targetId: "tgt-1",
    }));

    await act(async () => {
      await result.current.run();
    });

    expect(probeTarget).toHaveBeenCalledWith("tgt-1");
    expect(checkMockMcpHealth).not.toHaveBeenCalled();
    expect(result.current.status).toBe("ok");
    expect(result.current.rows.find((row) => row.key === "mcp")?.status).toBe("ok");
  });

  it("reports a gateway target probe error without falling back to direct MCP health", async () => {
    probeTarget.mockResolvedValueOnce(probeResult({
      errorCode: "UPSTREAM_CONNECT",
      httpStatus: 0,
      message: "connection refused",
      status: "error",
      toolCount: 0,
    }));

    const { result } = renderHook(() => useConnectionDiagnostics({
      liveDataLoaded: true,
      loadError: "",
      probeSupported: true,
      targetId: "tgt-1",
    }));

    await act(async () => {
      await result.current.run();
    });

    expect(result.current.status).toBe("error");
    expect(result.current.rows.find((row) => row.key === "mcp")?.detailParams).toEqual({
      detail: "UPSTREAM_CONNECT: connection refused",
    });
    expect(checkMockMcpHealth).not.toHaveBeenCalled();
  });

  it.each([
    { detail: "target probe unsupported", probeSupported: false, targetId: "tgt-1" },
    { detail: "no MCP target selected", probeSupported: true, targetId: "" },
  ])("fails closed when target probing cannot run ($detail)", async ({ detail, probeSupported, targetId }) => {
    const { result } = renderHook(() => useConnectionDiagnostics({
      liveDataLoaded: true,
      loadError: "",
      probeSupported,
      targetId,
    }));

    await act(async () => {
      await result.current.run();
    });

    expect(probeTarget).not.toHaveBeenCalled();
    expect(checkMockMcpHealth).not.toHaveBeenCalled();
    expect(result.current.status).toBe("error");
    expect(result.current.rows.find((row) => row.key === "mcp")?.detailParams).toEqual({ detail });
  });

  it("handles a rejected gateway target probe cleanly", async () => {
    probeTarget.mockRejectedValueOnce(new Error("forbidden"));

    const { result } = renderHook(() => useConnectionDiagnostics({
      liveDataLoaded: true,
      loadError: "",
      probeSupported: true,
      targetId: "tgt-1",
    }));

    await act(async () => {
      await result.current.run();
    });

    expect(result.current.status).toBe("error");
    expect(result.current.rows.find((row) => row.key === "mcp")?.detailParams).toEqual({ detail: "forbidden" });
    expect(checkMockMcpHealth).not.toHaveBeenCalled();
  });

  it("ignores a slow earlier diagnostics run that finishes after a newer run", async () => {
    const deferred: Array<(value: TargetProbeResult) => void> = [];
    probeTarget.mockImplementation(
      () => new Promise<TargetProbeResult>((resolve) => {
        deferred.push(resolve);
      }),
    );

    const { result } = renderHook(() => useConnectionDiagnostics({
      liveDataLoaded: true,
      loadError: "",
      probeSupported: true,
      targetId: "tgt-1",
    }));

    let firstRun = Promise.resolve();
    let secondRun = Promise.resolve();
    await act(async () => {
      firstRun = result.current.run();
      secondRun = result.current.run();
    });
    await vi.waitFor(() => expect(deferred).toHaveLength(2));

    await act(async () => {
      deferred[1](probeResult({ status: "ok" }));
      await secondRun;
    });
    expect(result.current.status).toBe("ok");

    await act(async () => {
      deferred[0](probeResult({ errorCode: "UPSTREAM_TIMEOUT", httpStatus: 0, message: "timed out", status: "error", toolCount: 0 }));
      await firstRun;
    });
    expect(result.current.status).toBe("ok");
  });
});
