import { useState } from "react";
import { useLoad, useView } from "../../hooks/useClient.ts";
import { liveTrees, oldDaemonMachine, openTrees, pickMachine } from "./trees.ts";

export function useTrees(project: string, thread?: string) {
  const live = useView([`chat:${project}`], (c) => c.core.threads(project));
  const ids = live.map((t) => t.id).join(",");
  const raw = useLoad((c) => c.call("editorTreesGet", { project }, "editorTrees"), [project, ids]);
  const list = useLoad((c) => c.call("machineList", {}, "machines"), []);
  const lastRun = useView(thread ? [`thread:${thread}`] : [], (c) =>
    thread ? (c.core.thread(thread).runs.at(-1)?.machine ?? "") : "",
  );
  const editors = (list.data?.machines ?? []).filter((m) => m.editor && m.online && m.status === "approved");
  const trees = liveTrees(raw.data?.trees ?? [], live);
  const [asked, setAsked] = useState("");
  const [showFinished, setShowFinished] = useState(false);
  const [folder, setFolder] = useState(false);
  const editorIds = editors.map((m) => m.id);
  const machine = raw.error
    ? oldDaemonMachine(editorIds, thread, lastRun, asked)
    : pickMachine(trees, editorIds, thread, asked);
  const [opened, setOpened] = useState<{ on: string; threads: string[] }>();
  const want = openTrees(trees, machine, thread, showFinished);
  const on = `${machine}|${showFinished}`;
  if (raw.data && machine && want.length > 0 && opened?.on !== on) setOpened({ on, threads: want });
  const shown = opened?.on === on ? opened.threads : [];
  const legacy = thread ? [thread] : folder ? [] : undefined;
  return {
    trees,
    machine,
    machineName: editors.find((m) => m.id === machine)?.name ?? "",
    holders: editors.filter((m) => trees.some((t) => t.machine === m.id)),
    shown,
    opens: raw.error ? legacy : shown.length > 0 ? shown : undefined,
    old: raw.error,
    looking: (!raw.data && !raw.error) || !list.data,
    showFinished,
    setShowFinished,
    openFolder: () => setFolder(true),
    ask: (id: string) => {
      if (editorIds.includes(id)) setAsked(id);
    },
  };
}
