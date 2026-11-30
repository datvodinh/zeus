import type { Place } from "../features/git/index.ts";
import { match } from "../lib/router.ts";

/** A chat's or thread's path with a change open over it: which, and which file. */
export interface GitRoute {
  place: Place;
  /** The project chat or thread under it. */
  project: string;
  thread: string;
  files: boolean;
  path?: string;
}

const tails = [
  ["", false],
  ["/files", true],
  ["/files/:path", true],
] as const;

/** Reads a path as a change opened from a chat or thread. */
export function gitRoute(path: string): GitRoute | null {
  for (const [tail, files] of tails) {
    let m = match(`/p/:project/pr/:owner/:name/:n${tail}`, path);
    if (m) return pull(m, `/p/${m.project}`, `chat:${m.project}`, m.project as string, "", files);
    m = match(`/t/:thread/pr/:owner/:name/:n${tail}`, path);
    if (m) {
      const t = m.thread as string;
      return pull(m, `/t/${t}`, `thread:${t}`, "", t, files);
    }
    m = match(`/t/:thread/changes${tail}`, path);
    if (m) {
      const t = m.thread as string;
      const place: Place = { base: `/t/${t}`, stream: `thread:${t}`, target: { kind: "work", thread: t } };
      return { place, project: "", thread: t, files, path: m.path };
    }
  }
  return null;
}

function pull(
  m: Record<string, string>,
  base: string,
  stream: string,
  project: string,
  thread: string,
  files: boolean,
): GitRoute {
  const target = {
    kind: "pull" as const,
    project,
    repo: `${m.owner}/${m.name}`.toLowerCase(),
    number: Number(m.n),
  };
  return { place: { base, stream, target }, project, thread, files, path: m.path };
}
