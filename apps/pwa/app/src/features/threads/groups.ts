import type { ThreadVm } from "@app/client";
import { type Is, stateOf } from "../../components/thread/state.ts";

const groups = ["Needs you", "Working", "Done"] as const;

export interface Group {
  name: (typeof groups)[number];
  threads: ThreadVm[];
}

const groupOf: Record<Is, Group["name"]> = {
  asks: "Needs you",
  failed: "Needs you",
  busy: "Working",
  waits: "Working",
  paused: "Working",
  done: "Done",
};

export function grouped(threads: ThreadVm[], asking: ReadonlySet<string>): Group[] {
  const sorted = threads.toSorted((a, b) => b.updatedMs - a.updatedMs);
  return groups
    .map((name) => ({
      name,
      threads: sorted.filter((t) => groupOf[stateOf(t, asking.has(t.id))] === name),
    }))
    .filter((g) => g.threads.length > 0);
}
