import type { DesktopVm, MachineVm } from "@app/client";
import { cx, LiveScreen } from "@app/ui";
import { useDesktop } from "../../hooks/machines/useDesktop.ts";
import { useView } from "../../hooks/useClient.ts";
import { useThreadsOn } from "../../hooks/useThreadsOn.ts";
import { navigate } from "../../lib/router.ts";
import { desktopPath, doingOn, sortDesktops } from "../../lib/window/desktop.ts";
import { RealScreenGroup } from "./RealScreenGroup.tsx";
import { RemoteGroup } from "./remote/RemoteGroup.tsx";

function Tile({ d }: { d: DesktopVm }) {
  const frame = useDesktop(d, true);
  return (
    <button
      type="button"
      className={cx("tile press", d.state === "off" && "off")}
      onClick={() => navigate(desktopPath(d))}
      data-testid={`desktop-${d.thread || d.id}`}
    >
      <span className="pv">
        <LiveScreen src={d.state === "ready" ? frame?.url : undefined} />
      </span>
      <span className="nm">
        <span className="t-strong one">{d.title}</span>
      </span>
      <span className="by t-sub t2 one" data-testid="desktop-tile-status">
        {doingOn(d)}
      </span>
    </button>
  );
}

export function DesktopGrid({ m }: { m: MachineVm }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const listed = new Set(
    useThreadsOn()
      .get(m.id)
      ?.map((t) => t.id),
  );
  const desks = sortDesktops(
    fleet.desktops.filter((d) => d.machine === m.id && d.kind !== "host" && !listed.has(d.thread)),
  );
  return (
    <>
      <RemoteGroup id={m.id} />
      {desks.length > 0 && (
        <section className="rowset" data-testid="desktops">
          <h2 className="sec">Screens</h2>
          <div className="tiles">
            {desks.map((d) => (
              <Tile key={d.id} d={d} />
            ))}
          </div>
        </section>
      )}
      {m.host && <RealScreenGroup m={m} />}
    </>
  );
}
