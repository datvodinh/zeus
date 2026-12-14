import type { ConnectionUse, CredentialInfo } from "@app/protocol";
import { Icon } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useNow } from "../../hooks/useNow.ts";
import { navigate } from "../../lib/router.ts";
import { Confirm } from "./Confirm.tsx";
import { placeLine, revokeWords } from "./words.ts";

/** The threads a person allowed the connection in, until each resolves, then the schedules saved naming it. */
export function AllowedIn({
  c,
  onRevoke,
}: {
  c: CredentialInfo;
  onRevoke: (thread: string) => Promise<void>;
}) {
  const now = useNow(30000);
  const [asking, setAsking] = useState<ConnectionUse>();
  const uses = [...c.allowed.filter((u) => u.thread), ...c.allowed.filter((u) => u.schedule)];
  return (
    <Grp head="Allowed in" testId="allowed-in">
      {uses.length === 0 && (
        <p className="l2" style={{ margin: 0, padding: "10px 14px" }} data-testid="allowed-none">
          No thread has it. A thread asks you the first time it needs it, and a schedule gets it when you save
          it naming it.
        </p>
      )}
      {uses.map((u) =>
        u.thread ? (
          <MCell
            key={`t:${u.thread}`}
            label={<Two title={u.title || u.thread} sub={placeLine(u, now)} />}
            value={
              <span className="row" style={{ gap: 8 }}>
                {u.running && <span className="chip">Running</span>}
                <button
                  type="button"
                  className="mbtn dest"
                  onClick={() => setAsking(u)}
                  data-testid="revoke-thread"
                >
                  Revoke
                </button>
              </span>
            }
            testId="allowed-thread"
          />
        ) : (
          <MCell
            key={`s:${u.schedule}`}
            label={<Two title={u.title || u.schedule} sub={placeLine(u, now)} />}
            value={<Icon name="chevR" size="s" />}
            onClick={() => navigate(`/p/${u.project}/schedules/${u.schedule}`)}
            testId="allowed-schedule"
          />
        ),
      )}
      {uses.length > 0 && (
        <p className="l3" style={{ margin: 0, padding: "8px 14px 12px", fontSize: 12.5 }}>
          A thread keeps it until it resolves. A new thread asks you the first time it needs it.
        </p>
      )}
      {asking && (
        <div style={{ padding: "10px 14px" }}>
          <Confirm
            words={revokeWords(c.name, asking.title || asking.thread)}
            action="Revoke"
            onConfirm={() => void onRevoke(asking.thread).then(() => setAsking(undefined))}
            onCancel={() => setAsking(undefined)}
            testId="confirm-revoke"
          />
        </div>
      )}
    </Grp>
  );
}

function Two({ title, sub }: { title: string; sub: string }) {
  return (
    <span className="col">
      <span>{title}</span>
      <small className="l2">{sub}</small>
    </span>
  );
}
