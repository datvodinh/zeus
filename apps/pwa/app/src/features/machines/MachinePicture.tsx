import type { MachineVm, ThreadVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { Face, type Mood } from "../../components/glass/index.ts";
import { picturesOf } from "../../components/machines/snapshots.ts";
import { useDesktop, useSnapshot } from "../../hooks/machines/useDesktop.ts";
import { useScreen } from "../../hooks/machines/useScreen.ts";
import { useView } from "../../hooks/useClient.ts";
import { realScreen } from "../../lib/window/desktop.ts";

export function usePicture(m: MachineVm, info: Machine | undefined, threads: ThreadVm[]): string | undefined {
  const screens = useView(
    threads.map((t) => `thread:${t.id}`),
    (c) => threads.map((t) => c.core.thread(t.id).screen),
  );
  const real = useView(["fleet"], (c) => realScreen(c.core.fleet().desktops, m.id));
  const live = m.online ? screens.find((s) => s?.live) : undefined;
  const kept = m.online && !live && picturesOf(info) === "on";
  const work = useScreen(live?.run, !!live);
  const still = useSnapshot(m.id, kept);
  const shown = useDesktop(real, true, m.online && m.hostOn && !live && !kept);
  return (live ? work : kept ? still : shown)?.url;
}

export function Seat({ m }: { m: MachineVm }) {
  const mood: Mood | undefined = m.status === "pending" ? "ask" : m.online ? undefined : "offline";
  return <Face mood={mood} large />;
}
