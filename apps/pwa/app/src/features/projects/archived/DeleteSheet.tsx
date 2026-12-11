// Deleting a project (contract 18): final, from the Archived list only, behind the passkey.
import { RequestError, stepped } from "@app/client";
import type { Project } from "@app/protocol";
import { Sheet } from "@app/ui";
import { useState } from "react";
import { useClient, useView } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";

/** What goes and what stays, in the prototype's words. */
export function deleteWords(p: Project, names: Record<string, string>): { goes: string; stays: string } {
  const on = names[p.coordinatorMachine] ?? "";
  const where = on ? `, on ${on}${p.coordinatorStandby ? " and its standby" : ""}` : "";
  return {
    goes: `Its chat, threads, files, schedules and memory go${where}, and so does its backup. This can't be undone.`,
    stays: p.repository ? `The repository ${p.repository} on GitHub is not touched.` : "",
  };
}

/** The line a refusal shows over the buttons. */
function refusal(e: unknown): string {
  if (e instanceof RequestError && e.reason === "update_computer") return e.message;
  if (e instanceof RequestError && e.code === "forbidden")
    return "Confirm with your passkey to delete this project.";
  return e instanceof Error && e.message ? e.message : "Couldn't delete the project";
}

/** The dialog: Cancel and Delete (red); Delete asks for the passkey only when the broker wants it. */
export function DeleteSheet({ p, onClose }: { p: Project; onClose: () => void }) {
  const c = useClient();
  const { reload } = useProjects();
  const names = useView(["fleet"], (cl) =>
    Object.fromEntries(cl.core.fleet().machines.map((m) => [m.id, m.name])),
  );
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const { goes, stays } = deleteWords(p, names);
  const go = async () => {
    setBusy(true);
    setErr("");
    try {
      await stepped(() => c.request("projectDelete", { id: p.id }));
      reload();
      onClose();
    } catch (e) {
      setErr(refusal(e));
    } finally {
      setBusy(false);
    }
  };
  return (
    <Sheet title={`Delete ${p.name}?`} onClose={onClose} detent="partial">
      <div className="col rsheet" data-testid="delete-sheet">
        <p className="t-fn">{goes}</p>
        {stays && <p className="t-fn l2">{stays}</p>}
        {err && (
          <p className="err" data-testid="delete-error">
            {err}
          </p>
        )}
        <div className="row end" style={{ gap: 8 }}>
          <button type="button" className="mbtn" onClick={onClose} data-testid="delete-cancel">
            Cancel
          </button>
          <button
            type="button"
            className="mbtn dest"
            onClick={() => void go()}
            disabled={busy}
            aria-busy={busy}
            data-testid="delete-confirm"
          >
            {busy ? "Deleting…" : "Delete"}
          </button>
        </div>
      </div>
    </Sheet>
  );
}
