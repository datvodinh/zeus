import type { ThreadView } from "@app/client";
import { cx, Icon, useDesk } from "@app/ui";
import { type MouseEvent, useLayoutEffect, useRef, useState } from "react";
import { openMenu, toggles } from "../../../components/menu/menu.ts";
import { useView } from "../../../hooks/useClient.ts";
import { navigate } from "../../../lib/router.ts";
import { machinePath } from "../../../lib/window/desktop.ts";
import { sized } from "../../../lib/window/sized.ts";

const narrowest = 440;

function useRoom() {
  const wide = useDesk();
  const ref = useRef<HTMLButtonElement>(null);
  const [room, setRoom] = useState(wide);
  useLayoutEffect(() => {
    const page = ref.current?.closest<HTMLElement>(".page");
    if (!wide || !page) return setRoom(wide);
    return sized(page, () => setRoom(page.offsetWidth >= narrowest));
  }, [wide]);
  return { ref, room };
}

export function OnMachine({ tv }: { tv: ThreadView }) {
  const { ref, room } = useRoom();
  const run = tv.runs.at(-1);
  const online = useView(["fleet"], (c) =>
    c.core.fleet().machines.some((m) => m.id === run?.machine && m.online),
  );
  if (!run?.machine) return null;
  const state = online ? "Connected" : "Offline";
  const open = () => navigate(machinePath(run.machine));
  const say = (e: MouseEvent<HTMLElement>) => {
    const from = e.currentTarget;
    if (!toggles(from)) return;
    openMenu({
      from,
      items: [{ label: run.machineName, value: state, onSelect: open, testId: "open-thread-machine" }],
      testId: "thread-machine-menu",
    });
  };
  return (
    <button
      ref={ref}
      type="button"
      className={cx("onmachine press", room ? "named t-sub" : "ib", !online && "off")}
      aria-label={`${run.machineName}, ${state}`}
      title={room ? undefined : run.machineName}
      onClick={room ? open : say}
      data-testid="thread-machine"
    >
      {room ? <span className="one">{run.machineName}</span> : <Icon name="screen" size={22} weight={1.9} />}
      <i className="lamp" />
    </button>
  );
}
