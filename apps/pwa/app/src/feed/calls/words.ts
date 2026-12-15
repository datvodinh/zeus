import type { Entry, Tool } from "./group.ts";

/** Whether a turn runs in this feed, and whether it waits on you (a call in flight is then held, not running). */
export interface Live {
  inTurn: boolean;
  blocked: boolean;
}

export interface Line {
  words: string;
  running: boolean;
  /** "2 failed", or nothing. */
  failed: string;
}

const shell = (t: Tool) => t.native === "Bash" || t.native === "shell";

export const kindOf = (t: Tool): string => (t.category === "execute" || shell(t) ? "execute" : t.category);

export const isRunning = (t: Tool) => t.status === "pending" || t.status === "in_progress";

export const failed = (t: Tool) =>
  !isRunning(t) && (t.status === "failed" || (kindOf(t) === "execute" && t.exitCode !== 0));

function inputOf(t: Tool): Record<string, unknown> {
  try {
    const v: unknown = JSON.parse(t.input || "{}");
    return v && typeof v === "object" ? (v as Record<string, unknown>) : {};
  } catch {
    return {};
  }
}

const text = (v: unknown) => (typeof v === "string" ? v : "");

export const commandOf = (t: Tool) => text(inputOf(t).command);

export const pathOf = (t: Tool) =>
  t.content.find((c) => c.path)?.path || text(inputOf(t).file_path) || text(inputOf(t).path);

/** What a call acted on, as typed: its command, the file's path, the pattern it looked for or the address. */
export function objectOf(t: Tool): string {
  const inp = inputOf(t);
  switch (kindOf(t)) {
    case "execute":
      return text(inp.command);
    case "read":
    case "edit":
      return pathOf(t);
    case "search":
      return text(inp.pattern) || text(inp.query);
    case "fetch":
      return text(inp.url) || text(inp.query);
    default:
      return "";
  }
}

const verbs: Record<string, [string, string]> = {
  Run: ["Ran", "Running"],
  Read: ["Read", "Reading"],
  Edit: ["Edited", "Editing"],
  Write: ["Wrote", "Writing"],
  Search: ["Searched", "Searching"],
  Find: ["Found", "Finding"],
  Fetch: ["Fetched", "Fetching"],
  List: ["Listed", "Listing"],
  Look: ["Looked", "Looking"],
  Click: ["Clicked", "Clicking"],
  "Right-click": ["Right-clicked", "Right-clicking"],
  "Double-click": ["Double-clicked", "Double-clicking"],
  Type: ["Typed", "Typing"],
  Press: ["Pressed", "Pressing"],
  Scroll: ["Scrolled", "Scrolling"],
  Check: ["Checked", "Checking"],
  Install: ["Installed", "Installing"],
  Build: ["Built", "Building"],
  Create: ["Created", "Creating"],
  Delete: ["Deleted", "Deleting"],
  Open: ["Opened", "Opening"],
  Start: ["Started", "Starting"],
  Test: ["Tested", "Testing"],
  Commit: ["Committed", "Committing"],
  Push: ["Pushed", "Pushing"],
  Update: ["Updated", "Updating"],
  Add: ["Added", "Adding"],
  Remove: ["Removed", "Removing"],
};

/** A title written as an order ("Run the tests") in the past or as it happens; any other first word stays. */
export function tense(title: string, now: boolean): string {
  const at = title.indexOf(" ");
  const first = at < 0 ? title : title.slice(0, at);
  const v = Object.hasOwn(verbs, first) ? verbs[first] : undefined;
  return v ? v[now ? 1 : 0] + title.slice(first.length) : title;
}

const base = (p: string) => p.replaceAll("\\", "/").split("/").at(-1) ?? p;

const fallback: Record<string, [string, string]> = {
  execute: ["Ran", "Running"],
  read: ["Read", "Reading"],
  edit: ["Edited", "Editing"],
  search: ["Searched for", "Searching for"],
  fetch: ["Fetched", "Fetching"],
  mcp: ["Used", "Using"],
};

/** A call's words: its own title in the right tense, else a verb and what it acted on. */
export function titleOf(t: Tool, now: boolean): string {
  if (t.title) return tense(t.title, now);
  const v = fallback[kindOf(t)];
  const kind = kindOf(t);
  const what = kind === "read" || kind === "edit" ? base(objectOf(t)) : objectOf(t);
  return v && what ? `${v[now ? 1 : 0]} ${what}` : t.native;
}

const counts: Record<string, [string, string]> = {
  search: ["searched the code", "searched the code {n} times"],
  read: ["read 1 file", "read {n} files"],
  edit: ["edited 1 file", "edited {n} files"],
  execute: ["ran 1 command", "ran {n} commands"],
  fetch: ["fetched 1 page", "fetched {n} pages"],
  mcp: ["used 1 tool", "used {n} tools"],
  look: ["looked at the screen", "looked at the screen {n} times"],
  click: ["clicked 1 time", "clicked {n} times"],
  type: ["typed 1 time", "typed {n} times"],
  scroll: ["scrolled 1 time", "scrolled {n} times"],
  other: ["did 1 step", "did {n} steps"],
};

function countKey(t: Tool): string {
  const kind = kindOf(t);
  if (kind === "computer") {
    const n = t.native.toLowerCase();
    if (n.includes("screenshot")) return "look";
    if (n.includes("type") || n.includes("key")) return "type";
    return n.includes("scroll") ? "scroll" : "click";
  }
  return Object.hasOwn(counts, kind) ? kind : "other";
}

/** "Searched the code, read 2 files": what several calls did, counted by kind in the order each first appears. */
export function summary(tools: Tool[]): string {
  const n = new Map<string, number>();
  for (const t of tools) n.set(countKey(t), (n.get(countKey(t)) ?? 0) + 1);
  const parts = [...n].map(([k, c]) => {
    const [one, many] = counts[k] ?? ["", ""];
    return c === 1 ? one : many.replace("{n}", String(c));
  });
  const all = parts.join(", ");
  return all.charAt(0).toUpperCase() + all.slice(1);
}

/** "14s", "6m 12s", "1h 4m". */
export function span(ms: number): string {
  const s = Math.max(1, Math.floor(ms / 1000));
  if (s < 60) return `${s}s`;
  if (s < 3600) return `${Math.floor(s / 60)}m ${s % 60}s`;
  return `${Math.floor(s / 3600)}h ${Math.floor(s / 60) % 60}m`;
}

/** How long a call took: "300 ms", "4.2 s", "1m 12s". */
export function durationOf(ms: number): string {
  if (ms < 1000) return `${Math.max(0, Math.round(ms))} ms`;
  return ms < 60_000 ? `${(ms / 1000).toFixed(1)} s` : span(ms);
}

/** A running call's clock: "0:04". */
export function clockOf(ms: number): string {
  const s = Math.max(0, Math.floor(ms / 1000));
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}

export function diffStat(diff: string): string {
  let a = 0;
  let d = 0;
  for (const l of diff.split("\n")) {
    if (l.startsWith("+") && !l.startsWith("+++")) a++;
    else if (l.startsWith("-") && !l.startsWith("---")) d++;
  }
  return `+${a} −${d}`;
}

export const outputOf = (t: Tool) =>
  t.output ||
  t.content
    .filter((c) => c.type !== "diff")
    .map((c) => c.text)
    .join("\n");

/** A finished call's result in a word: the lines an edit changed, the tests a command counted, its exit code. */
export function resultOf(t: Tool): string {
  const diff = t.content.find((c) => c.type === "diff");
  if (diff) return diffStat(diff.diff);
  if (kindOf(t) === "execute") {
    const m = /(\d+) (failed|passed)/.exec(outputOf(t));
    if (m) return `${m[1]} ${m[2]}`;
    if (t.exitCode) return `exit ${t.exitCode}`;
  }
  return t.status === "failed" ? "failed" : "";
}

/** How long a thought took; one that never closed (its turn ended on it) counts as a second. */
export const thoughtMs = (e: Extract<Entry, { kind: "thought" }>) => e.ms ?? 1000;

/** The entries a group shows: all of them but the thought still being thought. */
export const shown = (entries: Entry[], live: Live): Entry[] =>
  entries.filter((e) => !(e.kind === "thought" && e.ms === null && live.inTurn));

/** The words of a group's line; null when it has nothing to show yet. */
export function lineWords(entries: Entry[], live: Live): Line | null {
  const tools = entries.flatMap((e) => (e.kind === "call" ? [e.tool] : []));
  const n = tools.filter(failed).length;
  const fail = n ? `${n} failed` : "";
  const run = live.inTurn ? tools.findLast(isRunning) : undefined;
  if (run) return { words: titleOf(run, true), running: !live.blocked, failed: fail };
  const [first] = tools;
  if (!first) {
    const ms = shown(entries, live).reduce((sum, e) => sum + (e.kind === "thought" ? thoughtMs(e) : 0), 0);
    return ms ? { words: `Thought for ${span(ms)}`, running: false, failed: "" } : null;
  }
  return { words: tools.length === 1 ? titleOf(first, false) : summary(tools), running: false, failed: fail };
}
