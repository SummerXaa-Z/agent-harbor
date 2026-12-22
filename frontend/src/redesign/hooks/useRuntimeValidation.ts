import { useCallback, useMemo, useState } from "react";
import { callMcpRpc, createAgentKey, revokeAgentKey } from "../../api";
import { tx } from "../../localizedMessages";
import type { PermissionPackageWorkbenchPreview } from "../../permissionPackages";
import type { AccessContext } from "../model/accessContext";
import { apiErrorPresentation } from "../model/apiErrorCategory";
import {
  buildRuntimeValidationReadiness,
  classifyRuntimeValidationRun,
  isGatewayDenial,
  mcpProbeSucceeded,
  mcpToolCallPayload,
  mcpToolsListPayload,
  type RuntimeValidationBlocker,
  type RuntimeValidationPlan,
} from "../model/runtimeValidation";
import { useToast } from "../ui/Toast";
import { useRedesignI18n } from "./useRedesignI18n";

export interface RuntimeValidationState {
  blockers: RuntimeValidationBlocker[];
  plan: RuntimeValidationPlan | null;
  running: boolean;
  run: () => Promise<boolean>;
}

const runtimeValidationKeyName = "runtime validation key";

// Runs the go-live runtime validation with a throwaway agent key: one
// tools/list, one denied tools/call (when the draft blocks something), one
// allowed tools/call — then revokes the key either way. Returns true when
// any evidence landed so the caller can refresh readiness. A denied probe
// the gateway does not reject (a pre-existing grant wider than the package,
// round 6 finding #41) does not abort the run: the allowed probe still
// executes and the mismatch is diagnosed by name instead of dead-ending
// readiness with no explanation.
export function useRuntimeValidation({
  context,
  live,
  preview,
}: {
  context: AccessContext;
  live: boolean;
  preview: PermissionPackageWorkbenchPreview | null;
}): RuntimeValidationState {
  const { language, t } = useRedesignI18n();
  const showToast = useToast();
  const [running, setRunning] = useState(false);

  const readiness = useMemo(
    () => buildRuntimeValidationReadiness({
      allowedCapabilities: preview?.draft.allowedCapabilities ?? [],
      blockedCapabilities: preview?.draft.blockedCapabilities ?? [],
      context,
      hasApplication: Boolean(preview?.summary.applied || preview?.latestApplication),
      liveDataAvailable: live,
      runId: "",
    }),
    [context, live, preview],
  );

  const run = useCallback(async () => {
    if (running) return false;
    const plan = readiness.plan;
    if (!plan) return false;
    const runPlan = { ...plan, runId: `ui-validation-${Date.now().toString(36)}` };
    setRunning(true);
    let callerKeyId = "";
    let completedMessage = "";
    try {
      const callerKey = await createAgentKey(
        { agentId: runPlan.callerInstanceId, expiresInSeconds: 900, name: runtimeValidationKeyName },
        "",
      );
      callerKeyId = callerKey.id;
      const probe = (body: unknown) => callMcpRpc(runPlan.targetId, body, callerKey.key, runPlan.runId, "", runPlan.subjectId);
      const listRequest = mcpToolsListPayload();
      const toolList = await probe(listRequest);
      const deniedCall = runPlan.blockedCapabilityKey ? await probe(mcpToolCallPayload(runPlan.blockedCapabilityKey)) : null;
      const allowedRequest = mcpToolCallPayload(runPlan.allowedCapabilityKey);
      const allowedCall = await probe(allowedRequest);
      const outcome = classifyRuntimeValidationRun({
        allowedOk: mcpProbeSucceeded(allowedRequest, allowedCall),
        allowedStatus: allowedCall.status,
        blockedCapabilityKey: runPlan.blockedCapabilityKey,
        deniedStatus: deniedCall?.status ?? null,
        toolListOk: mcpProbeSucceeded(listRequest, toolList),
        toolListStatus: toolList.status,
      });
      if (outcome.kind === "toolListFailed" || outcome.kind === "allowedFailed") {
        const method = outcome.kind === "toolListFailed" ? listRequest.method : allowedRequest.method;
        showToast(tx(t, "rd.golive.validationRpcUnexpected", { method, status: outcome.status }), "danger");
        return false;
      }
      if (deniedCall?.status === 403 && !isGatewayDenial(deniedCall)) {
        showToast(tx(t, "rd.golive.validationRpcUnexpected", { method: "tools/call", status: 403 }), "danger");
        return false;
      }
      if (outcome.kind === "denyUnexpected") {
        showToast(
          tx(t, "rd.golive.validationDeniedUnexpected", { capability: outcome.blockedCapabilityKey, status: outcome.deniedStatus }),
          "danger",
        );
        return true;
      }
      completedMessage = outcome.deniedStatus
        ? tx(t, "rd.golive.validationDone", { allowed: outcome.allowedStatus, denied: outcome.deniedStatus })
        : tx(t, "rd.golive.validationDoneNoDenied", { allowed: outcome.allowedStatus });
      return true;
    } catch (error) {
      showToast(apiErrorPresentation(t, language, error, "error.permissionRuntimeValidationFailed").detail, "danger");
      return false;
    } finally {
      if (callerKeyId) {
        let revoked = false;
        try {
          const key = await revokeAgentKey(callerKeyId, "");
          revoked = key.id === callerKeyId && Boolean(key.revokedAt);
        } catch {
          // A failed request leaves the key's revocation unconfirmed.
        }
        if (!revoked) showToast(t("rd.golive.validationRevokeFailed"), "warning");
        else if (completedMessage) showToast(completedMessage);
      }
      setRunning(false);
    }
  }, [language, readiness.plan, running, showToast, t]);

  return { blockers: readiness.blockers, plan: readiness.plan, running, run };
}
