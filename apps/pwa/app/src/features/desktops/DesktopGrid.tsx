import type { DesktopVm, MachineVm } from "@app/client";
import { DesktopTile } from "@app/ui";
import { useView } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { RealScreenGroup } from "./RealScreenGroup.tsx";
import { useDesktop } from "./useDesktop.ts";
import { desktopPath, driven, driverOf, locked, sortDesktops } from "./words.ts";

function Tile({ d, shut }: { d: DesktopVm; shut: boolean }) {
  const fr = useDesktop(d, true, !shut);
  return (
    <DesktopTile
      title={d.title}
      status={driverOf(d)}
      state={d.state}
      active={driven(d)}
      locked={shut}
      src={fr?.url || null}
      video={fr?.video}
      onClick={() => navigate(desktopPath(d))}
      testId={d.kind === "host" ? "desktop-host" : d.standing ? "desktop-sandbox" : `desktop-${d.thread}`}
    />
  );
}

/** A computer's Screen group (the iPhone's Screen page, under the machine's picture): a tile per desktop with a live
 * thumbnail and who drives it, then the Real screen switches where the computer can show its own screen. */
export function DesktopGrid({ m }: { m: MachineVm }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  if (!m.desktops && !m.host) return null;
  const desks = sortDesktops(fleet.desktops.filter((d) => d.machine === m.id));
  return (
    <>
      {desks.length > 0 && (
        <div data-testid="desktops">
          <div className="mh">Screen</div>
          <div className="dgrid">
            {desks.map((d) => (
              <Tile key={d.id} d={d} shut={locked(d, fleet.machines)} />
            ))}
          </div>
        </div>
      )}
      {m.host && <RealScreenGroup m={m} />}
    </>
  );
}
