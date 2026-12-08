import type { PullVm, ThreadVm } from "@app/client";
import type { ReactNode } from "react";
import { CommitChip, PullChip } from "../components/git/index.ts";
import { ThreadTag } from "../components/thread/ThreadTag.tsx";
import { namesIn } from "../lib/git.ts";

/** A message's text: the threads, pull requests and commits it names are live tags in the sentence. */
export function tagged(text: string, at: { threads: ThreadVm[]; pulls: PullVm[]; base: string }): ReactNode {
  const parts = namesIn(text, at.pulls);
  if (parts.every((p) => typeof p === "string")) return text;
  return parts.map((p, i) => {
    if (typeof p === "string") return p;
    switch (p.kind) {
      case "thread":
        return <ThreadTag key={i} id={p.id} title={p.label} thread={at.threads.find((t) => t.id === p.id)} />;
      case "pull":
        return <PullChip key={i} repo={p.repo} number={p.number} pulls={at.pulls} base={at.base} />;
      case "commit":
        return <CommitChip key={i} sha={p.sha} url={p.url} />;
    }
    return null;
  });
}
