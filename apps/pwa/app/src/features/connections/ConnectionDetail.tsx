import type { CredentialInfo } from "@app/protocol";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { AllowedIn } from "./AllowedIn.tsx";
import { Confirm } from "./Confirm.tsx";
import { ConnectionAbout } from "./ConnectionAbout.tsx";
import { ScopeSheet } from "./ScopeSheet.tsx";
import { deleteWords, revokeAllWords } from "./words.ts";

/** A connection's page: what it is, where it is allowed, the computers it may be used on; Revoke and Delete. */
export function ConnectionDetail({ c, onChanged }: { c: CredentialInfo; onChanged: () => void }) {
  const cl = useClient();
  const [editing, setEditing] = useState(false);
  const [scope, setScope] = useState(false);
  const [asking, setAsking] = useState<"all" | "delete">();
  const threads = c.allowed.filter((u) => u.thread).length;
  const disallow = async (thread: string) => {
    try {
      await cl.request("credentialDisallow", { name: c.name, thread });
      toast("Connection revoked");
    } catch (e) {
      toast((e as Error).message);
    }
    onChanged();
  };
  const remove = async () => {
    try {
      await cl.request("credentialRevoke", { kind: c.kind, name: c.name, delete: true });
      toast("Connection deleted");
      navigate("/machines/connections", true);
    } catch (e) {
      toast((e as Error).message);
    }
    onChanged();
  };
  return (
    <div className="col pdet" style={{ gap: 16, maxWidth: 640 }} data-testid="connection-detail">
      <div className="row" style={{ gap: 14 }}>
        <b style={{ fontSize: 17 }}>{c.name}</b>
        <span className="sp" />
        <button type="button" className="mbtn" onClick={() => setEditing(true)} data-testid="conn-edit">
          Edit Connection
        </button>
      </div>
      <ConnectionAbout c={c} editing={editing} setEditing={setEditing} onChanged={onChanged} />
      <AllowedIn c={c} onRevoke={disallow} />
      <Grp head="Computers">
        <MCell
          label="May be used on"
          value={c.machines.length ? c.machines.join(", ") : "All"}
          onClick={() => setScope(true)}
          testId="scope-machines"
        />
      </Grp>
      {asking === "all" ? (
        <Confirm
          words={revokeAllWords(c)}
          action="Revoke Everywhere"
          onConfirm={() => void disallow("").then(() => setAsking(undefined))}
          onCancel={() => setAsking(undefined)}
          testId="confirm-revoke-all"
        />
      ) : asking === "delete" ? (
        <Confirm
          words={deleteWords(c)}
          action="Delete Connection"
          onConfirm={() => void remove()}
          onCancel={() => setAsking(undefined)}
          testId="confirm-delete"
        />
      ) : (
        <div className="row" style={{ gap: 8 }}>
          {threads > 0 && (
            <button
              type="button"
              className="mbtn dest"
              onClick={() => setAsking("all")}
              data-testid="revoke-all"
            >
              Revoke Everywhere
            </button>
          )}
          <button
            type="button"
            className="mbtn dest"
            onClick={() => setAsking("delete")}
            data-testid="delete"
          >
            Delete Connection
          </button>
        </div>
      )}
      {scope && (
        <ScopeSheet
          c={c}
          onClose={() => setScope(false)}
          onSaved={() => {
            setScope(false);
            onChanged();
          }}
        />
      )}
    </div>
  );
}
