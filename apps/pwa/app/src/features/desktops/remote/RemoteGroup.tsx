import type { RemoteDesktop } from "@app/protocol";
import { LiveScreen } from "@app/ui";
import { useEffect, useState } from "react";
import { Grp } from "../../../components/form/Grp.tsx";
import { useMachineRow } from "../../../components/machines/useMachineRow.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { useNow } from "../../../hooks/useNow.ts";
import { navigate } from "../../../lib/router.ts";
import { allowSteps, allowTitle, remoteLine, remotePath, stillLine } from "./words.ts";

/** A computer's remote desktop on its page, while it is on: its newest picture and Open, or what the computer waits
 * for. Its switch is in the page's settings. */
export function RemoteGroup({ id }: { id: string }) {
  const { m } = useMachineRow(id);
  const r = m?.screen?.remote;
  if (!m || !r || r.state === "off") return null;
  return (
    <Grp head="Remote Desktop" testId="remote-desktop">
      {r.state === "allow" ? (
        <div className="rmt-allow" data-testid="remote-allow">
          <b>{allowTitle(m)}</b>
          <span className="l2">{allowSteps(m)}</span>
        </div>
      ) : (
        <Entry id={id} r={r} />
      )}
    </Grp>
  );
}

function Entry({ id, r }: { id: string; r: RemoteDesktop }) {
  const c = useClient();
  const now = useNow(30_000);
  const [still, setStill] = useState("");
  useEffect(() => c.watchDesktop(`remote:${id}`, { thumb: true }, (f) => setStill(f.url)), [c, id]);
  const away = r.state === "unavailable" && r.reason === "away";
  const taken = stillLine(Number(r.stillMs), now);
  return (
    <div className="rmt-entry">
      <LiveScreen
        src={r.stillMs ? still : null}
        live={false}
        placeholder={away ? "Offline" : "No picture yet"}
      />
      <div className="row" style={{ gap: 8 }}>
        <span className="col" style={{ flex: 1, minWidth: 0 }}>
          <span data-testid="remote-line">{remoteLine(r)}</span>
          {taken && <small className="l2">{taken}</small>}
        </span>
        <button
          type="button"
          className="mbtn pri"
          disabled={away}
          onClick={() => navigate(remotePath(id))}
          data-testid="remote-open"
        >
          Open
        </button>
      </div>
    </div>
  );
}
