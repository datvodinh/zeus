import type { Entry } from "./group.ts";
import { failed, isRunning, kindOf, type Live } from "./words.ts";

function joins(e: Entry, live: Live): string | null {
  if (e.kind !== "call" || (live.inTurn && isRunning(e.tool)) || failed(e.tool)) return null;
  const kind = kindOf(e.tool);
  return kind === "computer" ? null : kind;
}

export function runsOf(entries: Entry[], live: Live): Entry[][] {
  const runs: Entry[][] = [];
  let last: string | null = null;
  for (const e of entries) {
    const kind = joins(e, live);
    if (kind !== null && kind === last) runs.at(-1)?.push(e);
    else runs.push([e]);
    last = kind;
  }
  return runs;
}
