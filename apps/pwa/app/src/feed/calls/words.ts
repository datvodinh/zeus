import { took } from "../../lib/format.ts";
import { counts } from "../../lib/git.ts";
import type { Entry, Tool } from "./group.ts";

export interface Live {
  inTurn: boolean;
  blocked: boolean;
}

export interface Line {
  words: string;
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
  Save: ["Saved", "Saving"],
  Change: ["Changed", "Changing"],
  Merge: ["Merged", "Merging"],
  Review: ["Reviewed", "Reviewing"],
  Resolve: ["Resolved", "Resolving"],
  Reopen: ["Reopened", "Reopening"],
  Pause: ["Paused", "Pausing"],
  Resume: ["Resumed", "Resuming"],
  Publish: ["Published", "Publishing"],
  Propose: ["Proposed", "Proposing"],
  Attach: ["Attached", "Attaching"],
  Get: ["Got", "Getting"],
  Message: ["Messaged", "Messaging"],
  Forward: ["Forwarded", "Forwarding"],
  Reply: ["Replied", "Replying"],
  Ask: ["Asked", "Asking"],
  Wait: ["Waited", "Waiting"],
};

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

export function titleOf(t: Tool, now: boolean): string {
  if (t.title) return tense(t.title, now);
  const kind = kindOf(t);
  const v = fallback[kind];
  const what = kind === "read" || kind === "edit" ? base(objectOf(t)) : objectOf(t);
  return v && what ? `${v[now ? 1 : 0]} ${what}` : t.native;
}

const tallies: Record<string, [string, string]> = {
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
  return Object.hasOwn(tallies, kind) ? kind : "other";
}

export function summary(tools: Tool[]): string {
  const n = new Map<string, number>();
  for (const t of tools) n.set(countKey(t), (n.get(countKey(t)) ?? 0) + 1);
  const parts = [...n].map(([k, c]) => {
    const [one, many] = tallies[k] ?? ["", ""];
    return c === 1 ? one : many.replace("{n}", String(c));
  });
  const all = parts.join(", ");
  return all.charAt(0).toUpperCase() + all.slice(1);
}

export function clockOf(ms: number): string {
  const s = Math.max(0, Math.floor(ms / 1000));
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}

function diffStat(diff: string): string {
  let additions = 0;
  let deletions = 0;
  for (const l of diff.split("\n")) {
    if (l.startsWith("+") && !l.startsWith("+++")) additions++;
    else if (l.startsWith("-") && !l.startsWith("---")) deletions++;
  }
  return counts({ additions, deletions });
}

export const outputOf = (t: Tool) =>
  t.output ||
  t.content
    .filter((c) => c.type !== "diff")
    .map((c) => c.text)
    .join("\n");

export function failureOf(t: Tool): string {
  if (!failed(t)) return "";
  const n = kindOf(t) === "execute" ? /(\d+) failed/.exec(outputOf(t))?.[1] : undefined;
  return n ? `${n} failed` : "Failed";
}

export function changedOf(tools: Tool[]): string {
  const diffs = tools.flatMap((t) => t.content.filter((c) => c.type === "diff").map((c) => c.diff));
  return diffs.length ? diffStat(diffs.join("\n")) : "";
}

export const thoughtMs = (e: Extract<Entry, { kind: "thought" }>) => e.ms ?? 1000;

export const shown = (entries: Entry[], live: Live): Entry[] =>
  entries.filter((e) => !(e.kind === "thought" && e.ms === null && live.inTurn));

export function lineWords(entries: Entry[], live: Live, counted: boolean): Line | null {
  const done = entries.flatMap((e) =>
    e.kind === "call" && !(live.inTurn && isRunning(e.tool)) ? [e.tool] : [],
  );
  const [first] = done;
  if (!first) {
    const ms = shown(entries, live).reduce((sum, e) => sum + (e.kind === "thought" ? thoughtMs(e) : 0), 0);
    return ms ? { words: `Thought for ${took(ms)}`, failed: "" } : null;
  }
  const n = done.filter(failed).length;
  if (done.length === 1) return { words: titleOf(first, false), failed: n ? "failed" : "" };
  return { words: counted ? `Ran ${done.length} steps` : summary(done), failed: n ? `${n} failed` : "" };
}
