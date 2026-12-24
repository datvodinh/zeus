import type { MachineVm, ThreadVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { cx, LiveScreen } from "@app/ui";
import { Face, work } from "../../components/glass/index.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { workOf } from "../../components/thread/doing.ts";
import { stateOf } from "../../components/thread/state.ts";
import { useView } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";
import { navigate } from "../../lib/router.ts";
import { desktopPath, machinePath, realScreen } from "../../lib/window/desktop.ts";
import { Seat, usePicture } from "./MachinePicture.tsx";
import { useMachineMenu } from "./useMachineMenu.ts";
import { lineOf } from "./words.ts";

export function MachineTile({
  m,
  info,
  threads,
  on,
}: {
  m: MachineVm;
  info: Machine | undefined;
  threads: ThreadVm[];
  on: boolean;
}) {
  const src = usePicture(m, info, threads);
  const menu = useMachineMenu(m, info);
  const real = useView(["fleet"], (c) => realScreen(c.core.fleet().desktops, m.id));
  const open = () => navigate(machinePath(m.id));
  const hold = useHold(() => ({
    testId: "machine-menu",
    items: [
      { label: "Open", onSelect: open, testId: "hold-open-machine" },
      ...(real && m.online
        ? [{ label: "Open Screen", onSelect: () => navigate(desktopPath(real)), testId: "hold-open-screen" }]
        : []),
      ...[...menu.editor, ...menu.pictures].map(({ onClick, ...it }) =>
        Object.assign(it, { onSelect: onClick }),
      ),
    ],
  }));
  const busy = m.online ? threads.find((t) => stateOf(t) === "busy") : undefined;
  return (
    <button
      {...hold}
      type="button"
      className={cx("tile press", !m.online && m.status !== "pending" && "off", on && "on")}
      onClick={open}
      data-testid="machine-card"
    >
      <span className="pv">{src ? <LiveScreen src={src} /> : <Seat m={m} />}</span>
      <span className="nm">
        <span className="t-strong one">{m.name}</span>
        {busy && <Busy t={busy} />}
      </span>
      <span className="by t-sub t2 one" data-testid="machine-line">
        {lineOf(m, threads)}
      </span>
    </button>
  );
}

function Busy({ t }: { t: ThreadVm }) {
  return <Face look={useLook(t.project)} mood={work[workOf(t)].mood} label="At work" />;
}
