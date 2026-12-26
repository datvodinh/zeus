import type { Machine, RemoteDesktop } from "@app/protocol";
import { cx, LiveScreen, Rows } from "@app/ui";
import { useEffect, useState } from "react";
import { useMachines } from "../../../hooks/machines/useMachines.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { useNow } from "../../../hooks/useNow.ts";
import { navigate } from "../../../lib/router.ts";
import { allowSteps, allowTitle, remoteLine, remotePath, stillLine } from "./words.ts";

/** A computer's remote desktop on its page, while it is on. Its switch is in the machine's Details. */
export function RemoteGroup({ id }: { id: string }) {
  const m = useMachines().machines.find((x) => x.id === id);
  const r = m?.screen?.remote;
  if (!m || !r || r.state === "off") return null;
  if (r.state === "allow")
    return (
      <Rows head="Remote Desktop" testId="remote-desktop">
        <div className="words1" data-testid="remote-allow">
          <b className="t-strong block">{allowTitle(m)}</b>
          <span className="t-sub t2 block">{allowSteps(m)}</span>
        </div>
      </Rows>
    );
  return (
    <section className="rowset" data-testid="remote-desktop">
      <h2 className="sec">Remote Desktop</h2>
      <div className="tiles">
        <Tile m={m} r={r} />
      </div>
    </section>
  );
}

function Tile({ m, r }: { m: Machine; r: RemoteDesktop }) {
  const c = useClient();
  const now = useNow(30_000);
  const [still, setStill] = useState("");
  useEffect(() => c.watchDesktop(`remote:${m.id}`, { thumb: true }, (f) => setStill(f.url)), [c, m.id]);
  const away = r.state === "unavailable" && r.reason === "away";
  return (
    <button
      type="button"
      className={cx("tile press", away && "off")}
      disabled={away}
      onClick={() => navigate(remotePath(m.id))}
      data-testid="remote-open"
    >
      <span className="pv">
        <LiveScreen src={r.stillMs ? still : null} />
      </span>
      <span className="nm">
        <span className="t-strong one" data-testid="remote-line">
          {remoteLine(r)}
        </span>
      </span>
      <span className="by t-sub t2 one">{stillLine(Number(r.stillMs), now) || "No picture yet"}</span>
    </button>
  );
}
