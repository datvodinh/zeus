import type { ThreadView } from "@app/client";
import { cx, Icon, useDesk } from "@app/ui";
import { type MouseEvent, useLayoutEffect, useRef, useState } from "react";
import { openMenu, toggles } from "../../../components/menu/menu.ts";
import { useView } from "../../../hooks/useClient.ts";
import { navigate } from "../../../lib/router.ts";
import { machinePath } from "../../../lib/window/desktop.ts";
import { sized } from "../../../lib/window/sized.ts";

const most = 180;

function fits(button: HTMLElement, name: HTMLElement): boolean {
  const bar = button.closest<HTMLElement>(".phead, .tbar");
  const title = bar?.querySelector<HTMLElement>(".ttl");
  const gap = bar?.querySelector<HTMLElement>(":scope > .grow, .ends > .grow");
  if (!title || !gap) return true;
  const lines = title.querySelectorAll<HTMLElement>(".one");
  const cut = Math.max(0, ...Array.from(lines, (l) => l.scrollWidth - l.clientWidth));
  const free = gap.offsetWidth + button.offsetWidth - cut;
  return Math.min(name.offsetWidth, most) <= free;
}

function useRoom(words: string) {
  const wide = useDesk();
  const ref = useRef<HTMLButtonElement>(null);
  const name = useRef<HTMLSpanElement>(null);
  const [room, setRoom] = useState(wide);
  // biome-ignore lint/correctness/useExhaustiveDependencies: new words take another width
  useLayoutEffect(() => {
    const button = ref.current;
    const page = button?.closest(".page");
    if (!wide || !page) return setRoom(wide);
    return sized(page, () => setRoom(!name.current || fits(button as HTMLElement, name.current)));
  }, [wide, words]);
  return { ref, name, room };
}

export function OnMachine({ tv }: { tv: ThreadView }) {
  const run = tv.runs.at(-1);
  const wide = useDesk();
  const { ref, name, room } = useRoom(`${run?.machineName} ${tv.thread?.title}`);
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
      className={cx(
        "onmachine press",
        room ? "named t-sub glass firm" : cx("ib", wide && "glass"),
        !online && "off",
      )}
      aria-label={`${run.machineName}, ${state}`}
      title={room ? undefined : run.machineName}
      onClick={room ? open : say}
      data-testid="thread-machine"
    >
      {room ? (
        <span className="one">{run.machineName}</span>
      ) : (
        <Icon name="screen" size={wide ? 18 : 22} weight={wide ? 2 : 1.9} />
      )}
      <i className="lamp" />
      <span
        ref={name}
        className="onmachine named t-sub sizer"
        data-name={run.machineName}
        aria-hidden="true"
      />
    </button>
  );
}
