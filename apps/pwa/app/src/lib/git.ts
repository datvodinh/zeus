// Names and patches for Git in the chat (contract 21).
import type { PullVm } from "@app/client";

export interface Line {
  kind: "hunk" | "same" | "add" | "del";
  old: number;
  new: number;
  text: string;
}

/** Added and removed lines, each only where there are some. */
export const counts = (n: { additions: number; deletions: number }) =>
  [n.additions && `+${n.additions}`, n.deletions && `−${n.deletions}`].filter(Boolean).join(" ");

const checked: Record<string, string> = {
  passed: "checks passed",
  failed: "a check failed",
  running: "checks running",
};

export function pullWords(p: Pick<PullVm, "number" | "state" | "checks">): string {
  const open = p.state === "open" || p.state === "draft";
  return [`#${p.number}`, p.state, open ? checked[p.checks] : ""].filter(Boolean).join(", ");
}

/** The same with its lines, for where a pull request is one line. */
export const pullLine = (p: Pick<PullVm, "number" | "state" | "checks" | "additions" | "deletions">) =>
  [pullWords(p), counts(p)].filter(Boolean).join(", ");

export const pullKey = (p: { repo: string; number: number }) => `${p.repo}#${p.number}`;

export function splitPath(path: string): { name: string; dir: string } {
  const i = path.lastIndexOf("/");
  return { name: path.slice(i + 1), dir: i < 0 ? "" : path.slice(0, i) };
}

/** What a name in a message stands for. */
type Named =
  | { kind: "thread"; id: string; label: string }
  | { kind: "pull"; repo: string; number: number }
  | { kind: "commit"; repo: string; sha: string; url: string };

const name =
  /\[([^\]\n]*)\]\(([^)\s]+)\)|https?:\/\/[^\s/)\]]+\/[\w.-]+\/[\w.-]+\/(?:pull\/\d+|commit\/[0-9a-f]{7,40})/g;

function pullAt(url: string, pulls: PullVm[]): Named | null {
  const m = /^https?:\/\/[^/]+\/([\w.-]+\/[\w.-]+)\/pull\/(\d+)/.exec(url);
  if (!m) return null;
  const repo = (m[1] as string).toLowerCase();
  const number = Number(m[2]);
  return pulls.some((p) => p.repo === repo && p.number === number) ? { kind: "pull", repo, number } : null;
}

function commitAt(url: string): Named | null {
  const m = /^https:\/\/github\.com\/([\w.-]+\/[\w.-]+)\/commit\/([0-9a-f]{7,40})$/.exec(url);
  return m ? { kind: "commit", repo: (m[1] as string).toLowerCase(), sha: m[2] as string, url } : null;
}

function target(href: string, label: string, pulls: PullVm[]): Named | null {
  let m = /^thread:([A-Za-z0-9_-]+)$/.exec(href);
  if (m) return { kind: "thread", id: m[1] as string, label };
  m = /^pr:([\w.-]+\/[\w.-]+)#(\d+)$/.exec(href);
  if (m) return { kind: "pull", repo: (m[1] as string).toLowerCase(), number: Number(m[2]) };
  m = /^commit:([\w.-]+\/[\w.-]+)@([0-9a-f]{7,40})$/.exec(href);
  if (m) {
    const repo = (m[1] as string).toLowerCase();
    const sha = m[2] as string;
    return { kind: "commit", repo, sha, url: `https://github.com/${repo}/commit/${sha}` };
  }
  return pullAt(href, pulls) ?? commitAt(href);
}

/** A message's text with the names in it. Anything else stays the text it was. */
export function namesIn(text: string, pulls: PullVm[]): (string | Named)[] {
  const out: (string | Named)[] = [];
  let at = 0;
  for (const m of text.matchAll(name)) {
    const to = m[2] === undefined ? target(m[0], "", pulls) : target(m[2], m[1] ?? "", pulls);
    if (!to) continue;
    if (m.index > at) out.push(text.slice(at, m.index));
    out.push(to);
    at = m.index + m[0].length;
  }
  if (at < text.length) out.push(text.slice(at));
  return out;
}

/** The lines of a file's unified hunks. */
export function patchLines(patch: string): Line[] {
  const out: Line[] = [];
  let o = 0;
  let n = 0;
  for (const raw of patch ? patch.split("\n") : []) {
    const h = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@ ?(.*)$/.exec(raw);
    if (h) {
      o = Number(h[1]);
      n = Number(h[2]);
      out.push({ kind: "hunk", old: 0, new: 0, text: h[3] ?? "" });
    } else if (raw.startsWith("+")) out.push({ kind: "add", old: 0, new: n++, text: raw.slice(1) });
    else if (raw.startsWith("-")) out.push({ kind: "del", old: o++, new: 0, text: raw.slice(1) });
    else if (raw.startsWith(" ") || raw === "")
      out.push({ kind: "same", old: o++, new: n++, text: raw.slice(1) });
  }
  return out;
}

export type Pair = { hunk?: Line; left?: Line; right?: Line };

/** The same lines side by side: what was removed against what was added. */
export function splitLines(lines: Line[]): Pair[] {
  const out: Pair[] = [];
  let dels: Line[] = [];
  let adds: Line[] = [];
  const flush = () => {
    for (let i = 0; i < Math.max(dels.length, adds.length); i++) out.push({ left: dels[i], right: adds[i] });
    dels = [];
    adds = [];
  };
  for (const l of lines) {
    if (l.kind === "del") dels.push(l);
    else if (l.kind === "add") adds.push(l);
    else {
      flush();
      out.push(l.kind === "hunk" ? { hunk: l } : { left: l, right: l });
    }
  }
  flush();
  return out;
}
