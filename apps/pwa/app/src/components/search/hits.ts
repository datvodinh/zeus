import type { ChatView, ThreadVm } from "@app/client";
import type { FileSearchResult, Project } from "@app/protocol";
import type { IconName } from "@app/ui";
import type { FileOpen } from "../../lib/fileOpen.ts";
import { when } from "../../lib/format.ts";
import { lastAt, lastWords, moodOf as moodOfProject } from "../../lib/project.ts";
import { base, isDir, line, size, trail } from "../files/words.ts";
import type { Mood } from "../glass/index.ts";
import { stateOf } from "../thread/state.ts";
import { preview } from "./preview.ts";

export interface Hit {
  id: string;
  kind: "project" | "place" | "thread" | "message" | "file" | "new";
  title: string;
  sub: string;
  mark?: string;
  project?: string;
  mood?: Mood;
  icon?: IconName;
  to?: string;
  file?: FileOpen;
}

interface Sources {
  projects: Project[];
  threads: ThreadVm[];
  chats: ChatView[];
  files: FileSearchResult | null;
  now?: number;
}

const moodOf = (t: ThreadVm): Mood | undefined => (stateOf(t) === "busy" ? "work" : undefined);

const projectHit = (p: Project): Hit => ({
  id: `p:${p.id}`,
  kind: "project",
  title: p.name,
  sub: lastWords(p),
  mark: when(lastAt(p)),
  project: p.id,
  mood: moodOfProject(p),
  to: `/p/${p.id}`,
});

export function searchHits(q: string, s: Sources): [string, Hit[]][] {
  const k = q.trim().toLowerCase();
  if (!k) return [];
  const has = (t: string) => t.toLowerCase().includes(k);
  const name = (id: string) => s.projects.find((p) => p.id === id)?.name ?? "";
  const projects = s.projects
    .filter((p) => has(p.name))
    .slice(0, 4)
    .map(projectHit);
  const threads: Hit[] = s.threads
    .filter((t) => has(t.title) || has(t.goal))
    .toSorted((a, b) => b.updatedMs - a.updatedMs)
    .slice(0, 6)
    .map((t) => ({
      id: `t:${t.id}`,
      kind: "thread",
      title: t.title,
      sub: name(t.project),
      mark: when(t.updatedMs, s.now),
      project: t.project,
      mood: moodOf(t),
      to: `/t/${t.id}`,
    }));
  const messages: Hit[] = s.chats
    .flatMap((c) =>
      c.items.flatMap((it) =>
        it.type === "message" && has(it.text)
          ? [{ id: it.id, project: c.project, text: it.text, ts: it.tsMs, mine: it.author === "human" }]
          : [],
      ),
    )
    .toSorted((a, b) => b.ts - a.ts)
    .slice(0, 6)
    .map((m) => ({
      id: `m:${m.id}`,
      kind: "message",
      title: preview(m.text),
      sub: m.mine && name(m.project) ? `You, in ${name(m.project)}` : name(m.project),
      mark: when(m.ts, s.now),
      project: m.project,
      to: `/p/${m.project}`,
    }));
  const named: Hit[] = (s.files?.names ?? []).slice(0, 6).map((e) => ({
    id: `f:${e.project}:${e.path}`,
    kind: "file",
    title: e.name || base(e.path),
    sub: line([name(e.project), isDir(e) ? trail(e.path) : size(Number(e.size))]),
    mark: when(Number(e.modifiedMs), s.now),
    project: e.project,
    file: { project: e.project, path: e.path, entry: e },
  }));
  const inside: Hit[] = (s.files?.lines ?? []).slice(0, Math.max(0, 6 - named.length)).map((l) => ({
    id: `l:${l.project}:${l.path}:${l.line}`,
    kind: "file",
    title: base(l.path),
    sub: l.snippet.trim(),
    mark: `Line ${l.line}`,
    project: l.project,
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

const places: [string, IconName, string][] = [
  ["Inbox", "inbox", "/inbox"],
  ["Agenda", "calendar", "/schedules"],
  ["Machines", "monitor", "/machines"],
  ["Agents", "monitor", "/machines/agents"],
  ["Connections", "key", "/machines/connections"],
  ["Settings", "gear", "/settings"],
];

const placeHits = (k: string): Hit[] =>
  places
    .filter(([title]) => title.toLowerCase().startsWith(k))
    .map(([title, icon, to]) => ({ id: `g:${to}`, kind: "place", title, sub: "", icon, to }));

const bare = (h: Hit): Hit => ({ ...h, sub: "", mark: undefined });
const atWork = (h: Hit): Hit => (h.mood === "work" ? { ...h, mark: "At work" } : h);
const asFile = (h: Hit): Hit => ({ ...h, mark: h.file?.line ? h.mark : "File" });

export function paletteHits(
  q: string,
  groups: [string, Hit[]][],
  projects: Project[],
  project?: string,
): Hit[] {
  const words = q.trim();
  if (!words) return [...projects.map(projectHit).map(bare), ...placeHits("").slice(0, 3)].slice(0, 9);
  const of = (head: string) => groups.find(([h]) => h === head)?.[1] ?? [];
  const hits = [
    ...of("Projects").map(bare),
    ...placeHits(words.toLowerCase()),
    ...of("Threads").map(atWork),
    ...of("Messages"),
    ...of("Files").map(asFile),
  ];
  const into = project ?? projects[0]?.id;
  if (!into) return hits;
  return [
    ...hits,
    {
      id: "new",
      kind: "new",
      title: "New thread",
      sub: `“${words}”`,
      icon: "plus",
      to: `/p/${into}/threads/new`,
    },
  ];
}
