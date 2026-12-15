import type { DesktopVm, Item } from "@app/client";
import { Sheet, StatusMark } from "@app/ui";
import { useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { CallsLine } from "../../feed/calls/CallsLine.tsx";
import { type CallsRow, fold, toolsOf } from "../../feed/calls/group.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { DesktopPicture } from "./DesktopPicture.tsx";
import { RealScreenSheet } from "./RealScreenSheet.tsx";
import { agentOf, desktopPath, driven, driverOf, findDesktop, locked } from "./words.ts";

/** The thread's latest run of calls, as its page draws it: one line that opens them. */
export function latestCalls(items: Item[]): CallsRow | undefined {
  return fold(items, true).findLast((r): r is CallsRow => r.type === "calls" && toolsOf(r).length > 0);
}

function Steps({ thread }: { thread: string }) {
  const tv = useView([`thread:${thread}`], (c) => c.core.thread(thread));
  const row = latestCalls(tv.items);
  if (!row) return null;
  const t = tv.thread;
  return (
    <div className="dsteps" data-testid="desktop-steps">
      <CallsLine
        row={row}
        at={{
          thread,
          live: { inTurn: !!t?.active && t.state === "working", blocked: t?.state === "needs_you" },
        }}
      />
    </div>
  );
}

/** Watching one desktop (the Apple apps' DesktopScreen): who drives it, the picture at its own shape, what the agent
 * on it is doing, and Open Thread pinned at the bottom; Control, Open or Turn On only on the real screen, since an
 * agent's own desktop is only watched. */
export function DesktopPage({ machine, id }: { machine: string; id: string }) {
  const c = useClient();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const [confirm, setConfirm] = useState(false);
  const [turnOn, setTurnOn] = useState(false);
  const d = findDesktop(fleet.desktops, id);
  const m = fleet.machines.find((x) => x.id === (d?.machine ?? machine));
  const back = <Back to={`/machines/${encodeURIComponent(machine)}`} label={m?.name ?? "Machines"} />;
  if (!d) return <Tbar title="" left={back} />;
  const shut = locked(d, fleet.machines);
  const control = () => navigate(`${desktopPath(d)}/control`);
  const open = (x: DesktopVm) =>
    c.request("desktopOpen", { machine: x.machine, kind: x.kind }).catch((e: Error) => toast(e.message));
  const lead = !d.thread;
  const kind = lead ? "mbtn pri lg" : "mbtn lg";
  return (
    <>
      <Tbar title={d.title} left={back} />
      <div className="mcols">
        <div className="mdet page-col dpage">
          <div className="row dstatus" data-testid="desktop-driver">
            <StatusMark kind={driven(d) ? "dot" : "off"} />
            {[driverOf(d), m?.name ?? ""].filter(Boolean).join(" · ")}
          </div>
          <DesktopPicture d={d} locked={shut} />
          {d.thread && <Steps thread={d.thread} />}
          <div className="dfoot">
            {d.thread && (
              <button
                type="button"
                className="mbtn pri lg"
                onClick={() => navigate(`/t/${d.thread}`)}
                data-testid="open-thread"
              >
                Open Thread
              </button>
            )}
            {d.kind !== "host" ? null : shut ? (
              <button
                type="button"
                className={kind}
                onClick={() => setTurnOn(true)}
                data-testid="desktop-turn-on"
              >
                Turn On
              </button>
            ) : d.state === "off" ? (
              <button type="button" className={kind} onClick={() => void open(d)} data-testid="desktop-open">
                Open
              </button>
            ) : (
              <button
                type="button"
                className={kind}
                disabled={d.state !== "ready"}
                onClick={() => (d.driver === "agent" ? setConfirm(true) : control())}
                data-testid="desktop-control"
              >
                Control
              </button>
            )}
          </div>
        </div>
      </div>
      {confirm && (
        <Sheet title={`Take control from ${agentOf(d)}?`} onClose={() => setConfirm(false)} detent="partial">
          <div className="col rsheet">
            <p className="l2">{d.threadTitle || "The thread"} waits until you hand back</p>
            <button type="button" className="mbtn pri lg" onClick={control} data-testid="take-control">
              Take Control
            </button>
            <button type="button" className="mbtn lg" onClick={() => setConfirm(false)}>
              Cancel
            </button>
          </div>
        </Sheet>
      )}
      {turnOn && m && <RealScreenSheet m={m} ask="screen" onClose={() => setTurnOn(false)} />}
    </>
  );
}
