import type { PullVm } from "@app/client";
import { stepUp } from "@app/client";
import { useEffect, useState } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { toast } from "../../lib/toast.ts";

/** Merge, asked once. Gone when the pull request is merged or closed; waits while a check fails or runs. */
export function MergeButton({
  pull,
  small,
  onMerged,
}: {
  pull: PullVm;
  small?: boolean;
  onMerged?: () => void;
}) {
  const c = useClient();
  const { projects } = useProjects();
  const [asking, setAsking] = useState(false);
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    if (!asking) return;
    const k = (e: KeyboardEvent) => e.key === "Escape" && setAsking(false);
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [asking]);
  if (pull.state !== "open" && pull.state !== "draft") return null;
  const off = busy || pull.state === "draft" || pull.checks === "failed" || pull.checks === "running";
  const merge = async () => {
    setAsking(false);
    setBusy(true);
    try {
      if (projects.find((p) => p.id === pull.project)?.env === "prod") await stepUp();
      await c.request("prMerge", {
        project: pull.project,
        repo: pull.repo,
        number: pull.number,
        headSha: pull.headSha,
      });
      onMerged?.();
    } catch (e) {
      toast((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className={small ? "gmerge small" : "gmerge"}>
      {asking && (
        <>
          <div className="gdim" onClick={() => setAsking(false)} onKeyDown={() => {}} />
          <button
            type="button"
            className="gconfirm glass"
            onClick={() => void merge()}
            data-testid="merge-confirm"
          >
            Merge into <span className="mono">{pull.base}</span>
          </button>
        </>
      )}
      <button
        type="button"
        className="gmbtn glass"
        disabled={off || asking}
        onClick={() => setAsking(true)}
        data-testid="merge"
      >
        Merge
      </button>
    </div>
  );
}
