import type { ThreadView } from "@app/client";
import { cx, Icon, useDesk } from "@app/ui";
import { type MouseEvent, useLayoutEffect, useRef, useState } from "react";
import { openMenu, toggles } from "../../../components/menu/menu.ts";
import { useView } from "../../../hooks/useClient.ts";
import { navigate } from "../../../lib/router.ts";
import { machinePath } from "../../../lib/window/desktop.ts";
import { sized } from "../../../lib/window/sized.ts";

const most = 180;
/** The first width of a pane (`PANE.base`): from here on the machine always has its name. */
const first = 414;

/** How wide the machine's name may be beside the thread's own, 0 where only its icon has room. */
function roomFor(page: Element, button: HTMLElement, name: HTMLElement): number {
  const bar = button.closest<HTMLElement>(".phead, .tbar");
  const title = bar?.querySelector<HTMLElement>(".ttl");
  const words = title?.querySelector<HTMLElement>(".tt");
  const called = title?.querySelector<HTMLElement>("[data-testid=title]");
  const gap = bar?.querySelector<HTMLElement>(":scope > .grow, .ends > .grow");
  if (!title || !words || !called || !gap) return most;
  const all = gap.offsetWidth + button.offsetWidth + title.offsetWidth;
  const whole = called.scrollWidth + title.offsetWidth - words.offsetWidth;
  if (whole + Math.min(name.offsetWidth, most) <= all) return most;
  return page.clientWidth >= first - 1 ? Math.min(most, Math.floor(all / 2)) : 0;
}

function useRoom(words: string) {
  const wide = useDesk();
  const ref = useRef<HTMLButtonElement>(null);
  const name = useRef<HTMLSpanElement>(null);
  const [room, setRoom] = useState(wide ? most : 0);
  // biome-ignore lint/correctness/useExhaustiveDependencies: new words take another width
  useLayoutEffect(() => {
    const button = ref.current;
    const page = button?.closest(".page");
    if (!wide || !button || !page) return setRoom(wide ? most : 0);
    return sized(page, () => setRoom(name.current ? roomFor(page, button, name.current) : most));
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
      style={room ? { maxWidth: room } : undefined}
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
