import { act, renderHook } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";
import type { PermissionPackageWorkbenchPreview } from "../../src/permissionPackages";
import { useRuntimeValidation } from "../../src/redesign/hooks/useRuntimeValidation";
import { emptyAccessContext } from "../../src/redesign/model/accessContext";

const { callMcpRpc, revokeAgentKey, toast } = vi.hoisted(() => ({
  callMcpRpc: vi.fn(), revokeAgentKey: vi.fn(), toast: vi.fn(),
}));
vi.mock("../../src/api", () => ({
  callMcpRpc,
  createAgentKey: async () => ({ id: "temporary", key: "fixture" }),
  revokeAgentKey,
}));
vi.mock("../../src/redesign/ui/Toast", () => ({ useToast: () => toast }));

const context = { ...emptyAccessContext, callerInstanceId: "caller", targetId: "target", subjectSelector: "user:example" };
const preview = {
  draft: { allowedCapabilities: [{ targetId: "target", key: "lookup" }], blockedCapabilities: [] },
  summary: { applied: true },
} as PermissionPackageWorkbenchPreview;

async function run() {
  const { result } = renderHook(() => useRuntimeValidation({ context, live: true, preview }));
  await act(async () => { await result.current.run(); });
  expect(revokeAgentKey).toHaveBeenCalledWith("temporary", "");
  expect(toast).toHaveBeenCalledTimes(1);
}

beforeEach(() => {
  vi.resetAllMocks();
  callMcpRpc.mockResolvedValueOnce({
    ok: true, status: 200, payload: { jsonrpc: "2.0", id: "tools-list", result: { tools: [{ name: "lookup" }] } },
  }).mockResolvedValue({
    ok: true, status: 200, payload: { jsonrpc: "2.0", id: "call-lookup", result: { content: [] } },
  });
  revokeAgentKey.mockResolvedValue({ id: "temporary", revokedAt: "2026-12-17T00:00:00Z" });
});

it("only reports success after revoking the temporary key", async () => {
  await run();
  expect(toast).toHaveBeenCalledWith("rd.golive.validationDoneNoDenied");
  expect(revokeAgentKey.mock.invocationCallOrder[0]).toBeLessThan(toast.mock.invocationCallOrder[0]);
});

it("warns instead of claiming a failed revocation succeeded", async () => {
  revokeAgentKey.mockRejectedValueOnce(new Error("unavailable"));
  await run();
  expect(toast).toHaveBeenCalledWith("rd.golive.validationRevokeFailed", "warning");
});

it.each([
  { id: "temporary" },
  { id: "different", revokedAt: "2026-12-17T00:00:00Z" },
])("requires revocation confirmation for the issued key (%o)", async (reply) => {
  revokeAgentKey.mockResolvedValueOnce(reply);
  await run();
  expect(toast).toHaveBeenCalledWith("rd.golive.validationRevokeFailed", "warning");
});

it("revokes the key and reports an MCP tool error even with HTTP 200", async () => {
  callMcpRpc.mockResolvedValueOnce({
    ok: true, status: 200, payload: { jsonrpc: "2.0", id: "call-lookup", result: { content: [], isError: true } },
  });
  await run();
  expect(toast).toHaveBeenCalledWith("rd.golive.validationRpcUnexpected", "danger");
});
