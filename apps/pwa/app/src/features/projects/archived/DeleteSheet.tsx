import { RequestError, stepped } from "@app/client";
import type { Project } from "@app/protocol";
import { Button, Sheet } from "@app/ui";
import { useState } from "react";
import { useClient, useView } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { because, whyOf } from "../../../lib/why.ts";

function deleteWords(p: Project, names: Record<string, string>): { goes: string; stays: string } {
  const on = names[p.coordinatorMachine] ?? "";
  const where = on ? `, on ${on}${p.coordinatorStandby ? " and its standby" : ""}` : "";
  return {
    goes: `Its chat, threads, files, schedules and memory go${where}, and so does its backup. This can’t be undone.`,
    stays: p.repository ? `The repository ${p.repository} on GitHub is not touched.` : "",
  };
}

function refusal(e: unknown): string {
  if (e instanceof RequestError && e.reason === "passkey")
    return "Confirm with your passkey to delete this project.";
  if (e instanceof RequestError && e.reason === "update_computer") return whyOf(e);
  return because("Couldn’t delete the project", e);
}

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
    <Sheet
      title={`Delete ${p.name}?`}
      onClose={onClose}
      testId="delete-sheet"
      foot={
        <>
          <Button main wide danger onClick={() => void go()} disabled={busy} testId="delete-confirm">
            {busy ? "Deleting…" : "Delete"}
          </Button>
          <Button wide clear onClick={onClose} testId="delete-cancel">
            Cancel
          </Button>
        </>
      }
    >
      <p>{goes}</p>
      {stays && <p className="t2">{stays}</p>}
      {err && (
        <p className="red" role="alert" data-testid="delete-error">
          {err}
        </p>
      )}
    </Sheet>
  );
}
