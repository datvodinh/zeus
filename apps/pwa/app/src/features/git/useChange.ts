import type { Client, PullVm, ThreadVm } from "@app/client";
import type { ChangedFile, ChangedFiles, CheckRun, PullRequest } from "@app/protocol";
import { useLoad, useView } from "../../hooks/useClient.ts";

/** A pull request, or a thread's work before it is one. */
export type Target =
  | { kind: "pull" /** empty: the thread's */; project: string; repo: string; number: number }
  | { kind: "work"; thread: string };

export interface Change {
  pull?: PullVm;
  thread?: ThreadVm;
  files: ChangedFile[];
  /** The thread's work: where it was read. */
  work?: ChangedFiles;
  checks: CheckRun[];
  denied: boolean;
  additions: number;
  deletions: number;
  loaded: boolean;
  error: string;
  /** Asks again: after a merge from here, for a pull request no chat or thread streams. */
  reload: () => void;
}

const pullOf = (p: PullRequest): PullVm => ({ ...p, checkedMs: Number(p.checkedMs) });

/** A big pull request stops here; the rest is on the code host. */
const maxPages = 10;

async function allFiles(
  c: Client,
  t: { project: string; repo: string; number: number },
): Promise<ChangedFile[]> {
  const out: ChangedFile[] = [];
  let page = 1;
  while (page && page <= maxPages) {
    // oxlint-disable-next-line no-await-in-loop -- pages come in order
    const r = await c.call(
      "prFiles",
      { project: t.project, repo: t.repo, number: t.number, page },
      "changedFiles",
    );
    out.push(...r.files);
    page = r.nextPage;
  }
  return out;
}

export function useChange(target: Target, stream: string): Change {
  const project = useView([stream], (c) =>
    target.kind === "pull" && stream.startsWith("thread:")
      ? (c.core.thread(stream.slice(7)).thread?.project ?? "")
      : target.kind === "pull"
        ? target.project
        : "",
  );
  const pull = target.kind === "pull" ? { project, repo: target.repo, number: target.number } : undefined;
  const key = pull ? `${pull.repo}#${pull.number}` : "";
  const live = useView([stream], (c) =>
    pull
      ? c.core.pulls(pull.project).find((p) => p.repo === pull.repo && p.number === pull.number)
      : undefined,
  );
  const threadId = target.kind === "work" ? target.thread : (live?.thread ?? "");
  const thread = useView([stream], (c) =>
    threadId ? (c.core.thread(threadId).thread ?? undefined) : undefined,
  );
  const asked = useLoad(
    async (c) =>
      pull?.project
        ? pullOf(
            await c.call(
              "prGet",
              { project: pull.project, repo: pull.repo, number: pull.number },
              "pullRequest",
            ),
          )
        : undefined,
    [stream, project, key],
  );
  const p = live && live.checkedMs >= (asked.data?.checkedMs ?? 0) ? live : asked.data;
  const sha = p?.headSha ?? "";
  const files = useLoad((c) => (pull && sha ? allFiles(c, pull) : Promise.resolve(undefined)), [key, sha]);
  const checks = useLoad(
    async (c) =>
      pull && sha
        ? c.call("prChecks", { project: pull.project, repo: pull.repo, number: pull.number }, "checkRuns")
        : undefined,
    [key, sha, p?.checks],
  );
  const work = useLoad(
    async (c) =>
      target.kind === "work" ? c.call("threadDiff", { thread: target.thread }, "changedFiles") : undefined,
    [stream, threadId, thread?.changes.asOfMs, thread?.state],
  );
  if (pull)
    return {
      pull: p,
      thread,
      files: files.data ?? [],
      checks: checks.data?.checks ?? [],
      denied: checks.data?.denied ?? false,
      additions: p?.additions ?? 0,
      deletions: p?.deletions ?? 0,
      loaded: !!files.data,
      error: asked.error || files.error,
      reload: asked.reload,
    };
  return {
    thread,
    files: work.data?.files ?? [],
    work: work.data,
    checks: [],
    denied: false,
    additions: work.data?.additions ?? 0,
    deletions: work.data?.deletions ?? 0,
    loaded: !!work.data,
    error: work.error,
    reload: work.reload,
  };
}
