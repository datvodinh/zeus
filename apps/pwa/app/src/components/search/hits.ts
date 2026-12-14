import type { ChatView, ThreadVm } from "@app/client";
import type { FileSearchResult, Project } from "@app/protocol";
import type { FileOpen } from "../../lib/fileOpen.ts";
import { dayTime } from "../../lib/format.ts";
import { base, isDir, line, size, trail } from "../files/words.ts";
import { stateLine } from "../thread/stateLine.ts";
import { preview } from "./preview.ts";

export interface Hit {
  id: string;
  kind: "project" | "thread" | "message" | "file";
  title: string;
  sub: string;
  /** A page to open, or a file for the viewer. */
  to?: string;
  file?: FileOpen;
}

export interface Sources {
  projects: Project[];
  threads: ThreadVm[];
  chats: ChatView[];
  files: FileSearchResult | null;
  now?: number;
}

/** What search lists for a query, as MacPaletteHits.swift: Projects (4), Threads (6, by title or goal, newest
 * first), Messages (6, from the chats the client holds, newest first) and Files (6, names then lines). */
export function searchHits(q: string, s: Sources): [string, Hit[]][] {
  const k = q.trim().toLowerCase();
  if (!k) return [];
  const has = (t: string) => t.toLowerCase().includes(k);
  const name = (id: string) => s.projects.find((p) => p.id === id)?.name ?? "";
  const projects: Hit[] = s.projects
    .filter((p) => has(p.name))
    .slice(0, 4)
    .map((p) => ({ id: `p:${p.id}`, kind: "project", title: p.name, sub: "Project", to: `/p/${p.id}` }));
  const threads: Hit[] = s.threads
    .filter((t) => has(t.title) || has(t.goal))
    .toSorted((a, b) => b.updatedMs - a.updatedMs)
    .slice(0, 6)
    .map((t) => ({
      id: `t:${t.id}`,
      kind: "thread",
      title: t.title,
      sub: line([name(t.project), stateLine(t)]),
      to: `/t/${t.id}`,
    }));
  const messages: Hit[] = s.chats
    .flatMap((c) =>
      c.items.flatMap((it) =>
        it.type === "message" && has(it.text)
          ? [{ id: it.id, project: c.project, text: it.text, ts: it.tsMs }]
          : [],
      ),
    )
    .toSorted((a, b) => b.ts - a.ts)
    .slice(0, 6)
    .map((m) => ({
      id: `m:${m.id}`,
      kind: "message",
      title: preview(m.text),
      sub: line([name(m.project), dayTime(m.ts, s.now)]),
      to: `/p/${m.project}`,
    }));
  const named: Hit[] = (s.files?.names ?? []).slice(0, 6).map((e) => ({
    id: `f:${e.project}:${e.path}`,
    kind: "file",
    title: e.name || base(e.path),
    sub: line([name(e.project), isDir(e) ? trail(e.path) : size(Number(e.size))]),
    file: { project: e.project, path: e.path, entry: e },
  }));
  const inside: Hit[] = (s.files?.lines ?? []).slice(0, Math.max(0, 6 - named.length)).map((l) => ({
    id: `l:${l.project}:${l.path}:${l.line}`,
    kind: "file",
    title: base(l.path),
    sub: line([name(l.project), `line ${l.line}`, l.snippet.trim()]),
    file: { project: l.project, path: l.path, line: l.line },
  }));
  const groups: [string, Hit[]][] = [
    ["Projects", projects],
    ["Threads", threads],
    ["Messages", messages],
    ["Files", [...named, ...inside]],
  ];
  return groups.filter(([, hits]) => hits.length > 0);
}
