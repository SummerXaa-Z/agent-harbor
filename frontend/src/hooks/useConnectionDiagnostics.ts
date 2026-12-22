import { useCallback, useMemo, useRef, useState } from "react";
import {
  checkApiHealth,
  fetchConsoleSession,
  fetchManagementMcpToolsCatalog,
  probeTarget,
  type HealthCheckResult
} from "../api";
import {
  buildConnectionDiagnosticRows,
  connectionDiagnosticsSummaryStatus,
  managementMcpCatalogDiagnosticFromResult,
  type ConnectionDiagnosticRow,
  type ConnectionDiagnosticStatus,
  type ManagementMcpCatalogDiagnostic
} from "../connectionDiagnostics";

interface UseConnectionDiagnosticsArgs {
  liveDataLoaded: boolean;
  loadError: string;
  probeSupported: boolean;
  targetId: string;
}

export function useConnectionDiagnostics({
  liveDataLoaded,
  loadError,
  probeSupported,
  targetId
}: UseConnectionDiagnosticsArgs) {
  const [checking, setChecking] = useState(false);
  const [rows, setRows] = useState<ConnectionDiagnosticRow[]>([]);
  const [checkedAt, setCheckedAt] = useState<Date | null>(null);
  const status = useMemo<ConnectionDiagnosticStatus | null>(() => {
    return rows.length > 0 ? connectionDiagnosticsSummaryStatus(rows) : null;
  }, [rows]);

  const reset = useCallback(() => {
    setRows([]);
    setCheckedAt(null);
  }, []);

  const runIdRef = useRef(0);

  const run = useCallback(async () => {
    // Re-running diagnostics must not let a slower earlier run overwrite the
    // newer rows or clear checking early.
    const runId = ++runIdRef.current;
    setChecking(true);
    try {
      const session = await fetchConsoleSession().catch(() => null);
      const [apiHealth, mcpHealth, mcpCatalog] = await Promise.all([
        checkApiHealth(),
        probeMcpHealth(targetId, probeSupported),
        fetchManagementMcpToolsCatalog()
          .then(managementMcpCatalogDiagnosticFromResult)
          .catch((error): ManagementMcpCatalogDiagnostic => ({
            message: error instanceof Error ? error.message : "management MCP tool catalog unavailable",
            status: "error"
          }))
      ]);
      if (runId !== runIdRef.current) return;
      setRows(buildConnectionDiagnosticRows({
        apiHealth,
        liveDataLoaded,
        loadError,
        mcpCatalog,
        mcpHealth,
        session
      }));
      setCheckedAt(new Date());
    } finally {
      if (runId === runIdRef.current) {
        setChecking(false);
      }
    }
  }, [liveDataLoaded, loadError, probeSupported, targetId]);

  return {
    checkedAt,
    checking,
    reset,
    rows,
    run,
    status
  };
}

// Probe the selected MCP target through the gateway API so the browser never
// opens a direct connection to an upstream MCP server or a hardcoded local port.
async function probeMcpHealth(targetId: string, probeSupported: boolean): Promise<HealthCheckResult> {
  if (!probeSupported) {
    return { status: "error", message: "target probe unsupported" };
  }
  const id = targetId.trim();
  if (!id) {
    return { status: "error", message: "no MCP target selected" };
  }
  try {
    const result = await probeTarget(id);
    if (result.status === "ok") {
      return { status: "ok", message: "ok" };
    }
    const detail = [result.errorCode?.trim(), result.message?.trim()].filter(Boolean).join(": ");
    return { status: "error", message: detail || "target probe failed" };
  } catch (error) {
    return {
      status: "error",
      message: error instanceof Error ? error.message : "target probe failed"
    };
  }
}
