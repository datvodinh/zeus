import type { ArtifactVm, ThreadVm } from "@app/client";
import type { FileEntry } from "@app/protocol";
import { cx, useDesk } from "@app/ui";
import { type ReactNode, useRef, useState } from "react";
import { Empty } from "../../components/chrome/Empty.tsx";
import { Listed } from "../../components/chrome/Listed.tsx";
import { More } from "../../components/chrome/More.tsx";
import { newest, useLiveFiles } from "../../components/files/useFiles.ts";
import { isDir, readOnly } from "../../components/files/words.ts";
import { stateOf } from "../../components/thread/state.ts";
import { ThreadRow } from "../../components/thread/ThreadRow.tsx";
import { threadMenu } from "../../feed/actions/threadMenu.ts";
import { useOpenQuestions } from "../../feed/question/AskOr.tsx";
import { askingOf } from "../../feed/question/answers.ts";
import { useMoves } from "../../hooks/page/useMoves.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { type Group, grouped } from "./groups.ts";
import { ThreadMade } from "./ThreadMade.tsx";

const SHOWN = 5;
const none: never[] = [];

function useFilesOf(project: string): Map<string, FileEntry[]> {
  const { data } = useLiveFiles(project, newest);
  const by = new Map<string, FileEntry[]>();
  for (const e of data ?? none) {
    const thread = e.by?.threadId;
    if (!thread || isDir(e) || readOnly(e)) continue;
    by.set(thread, [...(by.get(thread) ?? []), e]);
  }
  return by;
}

export function ThreadsScreen({ project }: { project: string }) {
  const chat = useView([`chat:${project}`], (x) => x.core.chat(project));
  const files = useFilesOf(project);
  const list = useRef<HTMLDivElement>(null);
  useMoves(list);
  const asking = askingOf(useOpenQuestions(chat.items));
  if (chat.loaded && chat.threads.length === 0)
    return <Empty project={project} item="pencil" words="No threads yet" testId="threads-empty" />;
  return (
    <div className="bare" ref={list} data-testid="threads-grid">
      {grouped(chat.threads, asking).map((g) => (
        <Part key={g.name} g={g}>
          {(t) => (
            <Card
              key={t.id}
              t={t}
              asked={asking.has(t.id)}
              artifacts={chat.artifacts.filter((a) => a.thread === t.id)}
              files={files.get(t.id) ?? none}
            />
          )}
        </Part>
      ))}
    </div>
  );
}

function Part({ g, children }: { g: Group; children: (t: ThreadVm) => ReactNode }) {
  const [all, setAll] = useState(false);
  const few = g.name === "Done" && !all && g.threads.length > SHOWN + 1;
  return (
    <>
      <Listed words={g.name} count={g.threads.length} />
      {(few ? g.threads.slice(0, SHOWN) : g.threads).map(children)}
      {few && (
        <More count={g.threads.length - SHOWN} onClick={() => setAll(true)} testId="overview-more-done" />
      )}
    </>
  );
}

function Card({
  t,
  asked,
  artifacts,
  files,
}: {
  t: ThreadVm;
  asked: boolean;
  artifacts: ArtifactVm[];
  files: FileEntry[];
}) {
  const c = useClient();
  const wide = useDesk();
  const watch = !wide && stateOf(t, asked) === "busy";
  const screen = useView(watch ? [`thread:${t.id}`] : none, (x) =>
    watch ? x.core.thread(t.id).screen : undefined,
  );
  const run = screen?.live ? screen.run : undefined;
  const made = !!run || artifacts.length > 0 || files.length > 0;
  return (
    <div className={cx("tcard", made && "has")} data-moves={t.id}>
      <ThreadRow t={t} asked={asked} marked={!wide} menu={() => threadMenu(c, t.id, t)} />
      {made && <ThreadMade t={t} run={run} artifacts={artifacts} files={files} />}
    </div>
  );
}
