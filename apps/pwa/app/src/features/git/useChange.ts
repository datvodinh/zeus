import type { Client, PullVm, ThreadVm } from "@app/client";
import type { ChangedFile, ChangedFiles, CheckRun, PullRequest } from "@app/protocol";
import { useState } from "react";
import { useLoad, useView } from "../../hooks/useClient.ts";

/** A pull request, or a thread's work before it is one. */
export type Target =
  | { kind: "pull" /** empty: the thread's */; project: string; repo: string; number: number }
  | { kind: "work"; thread: string };

export interface Change {
  /** Empty until the thread it was opened from is known. */
  project: string;
  pull?: PullVm;
  thread?: ThreadVm;
  /** The first of them while a big pull request is still read. */
  files: ChangedFile[];
  /** The thread's work: where it was read. */
  work?: ChangedFiles;
  checks: CheckRun[];
  denied: boolean;
  additions: number;
  deletions: number;
  /** All files are there. */
  loaded: boolean;
  /** Why they are not. Without it, and not loaded, the question for them is on its way. */
  error: string;
  /** The thread it was opened from is gone. */
  gone: boolean;
  /** Asks again: after a merge from here, for a pull request no chat or thread streams. */
  reload: () => void;
  /** Asks for everything again, after an error. */
  retry: () => void;
}

const pullOf = (p: PullRequest): PullVm => ({ ...p, checkedMs: Number(p.checkedMs) });

/** A big pull request stops here; the rest is on the code host. */
const maxPages = 10;

async function allFiles(
  c: Client,
  t: { project: string; repo: string; number: number },
  first: (files: ChangedFile[]) => void,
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
    if (page) first([...out]);
  }
  return out;
}

export function useChange(target: Target, stream: string): Change {
  const from = useView([stream], (c) =>
    stream.startsWith("thread:") ? c.core.thread(stream.slice(7)) : undefined,
  );
  const project = target.kind === "work" ? "" : from ? (from.thread?.project ?? "") : target.project;
  const gone = !!from?.loaded && !from.thread;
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
  // The files wait for the pull request's own answer, whatever it is: until then nobody knows which commit is the newest.
  const settled = !!(sha || asked.data || asked.error);
  const [first, setFirst] = useState({ key, files: [] as ChangedFile[] });
  const more = (got: ChangedFile[]) =>
    setFirst((had) => (had.key === key && had.files.length >= got.length ? had : { key, files: got }));
  const files = useLoad(
    (c) => (pull?.project && settled ? allFiles(c, pull, more) : Promise.resolve(undefined)),
    [key, project, sha, settled],
  );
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
      project,
      pull: p,
      thread,
      files: files.data ?? (first.key === key ? first.files : []),
      checks: checks.error ? [] : (checks.data?.checks ?? []),
      denied: !checks.error && (checks.data?.denied ?? false),
      additions: p?.additions ?? 0,
      deletions: p?.deletions ?? 0,
      loaded: !!files.data,
      error: files.error,
      gone,
      reload: asked.reload,
      retry: () => {
        asked.reload();
        files.reload();
      },
    };
  return {
    project: thread?.project ?? "",
    thread,
    files: work.data?.files ?? [],
    work: work.data,
    checks: [],
    denied: false,
    additions: work.data?.additions ?? 0,
    deletions: work.data?.deletions ?? 0,
    loaded: !!work.data,
    error: work.error,
    gone,
    reload: work.reload,
    retry: work.reload,
  };
}
