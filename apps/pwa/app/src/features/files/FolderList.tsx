import type { FileEntry } from "@app/protocol";
import { Icon } from "@app/ui";
import { type ReactNode, useContext, useEffect, useRef, useState } from "react";
import { FileRow } from "../../components/files/FileRow.tsx";
import { fileSub, folder, isDir } from "../../components/files/words.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { ClientContext } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { openFile } from "../../lib/fileOpen.ts";
import { memory, memoryNames, ordered, rootFiles, rootFolders } from "./order.ts";
import { fileRowMenu } from "./rowMenu.ts";
import { listFiles, useLiveFiles } from "./useFiles.ts";

const folderSub: Record<string, string> = {
  outputs: "From threads",
  uploads: "From you",
  memory: "Read only",
};

function Group({ head, children }: { head?: string; children: ReactNode }) {
  return (
    <div>
      {head && <div className="mh">{head}</div>}
      <div className="fgrp">{children}</div>
    </div>
  );
}

/** Files that came in since the last look, lit for 2 s (FileScreens.swift, apply). */
function useFresh(recent: FileEntry[] | undefined): Set<string> {
  const seen = useRef<Set<string> | null>(null);
  const [fresh, setFresh] = useState<Set<string>>(new Set());
  useEffect(() => {
    if (!recent) return;
    const now = new Set(recent.map((e) => `${e.path}@${e.version}`));
    const before = seen.current;
    seen.current = now;
    if (!before) return;
    const lit = recent.filter((e) => !before.has(`${e.path}@${e.version}`)).map((e) => e.path);
    if (!lit.length) return;
    setFresh(new Set(lit));
    const t = setTimeout(() => setFresh(new Set()), 2000);
    return () => clearTimeout(t);
  }, [recent]);
  return fresh;
}

/** A file's row with its menu by right-click or hold: Open, Download, Delete. */
function HeldRow(p: Omit<Parameters<typeof FileRow>[0], "hold">) {
  const c = useContext(ClientContext);
  const inGit = !!useProjects().projects.find((x) => x.id === p.project)?.repository;
  const hold = useHold(() => (c ? fileRowMenu(c, p.project, p.entry, p.onClick, inGit) : null));
  return <FileRow {...p} hold={hold} />;
}

/** A project's Files (FileScreens.swift): the root has Recent (the four newest), the folders, its files and Recently
 * Deleted; a folder lists its folders, then its files newest first; Memory is read only. Lists stay live. */
export function FolderList({
  project,
  dir,
  onDir,
}: {
  project: string;
  dir: string;
  onDir: (path: string) => void;
}) {
  const root = dir === "";
  const list = useLiveFiles(project, (c) => listFiles(c, project, { prefix: dir }), [dir]);
  const recent = useLiveFiles(
    project,
    (c) =>
      root
        ? listFiles(c, project, { recursive: true, order: "modified_desc", limit: 4 })
        : Promise.resolve([]),
    [dir],
  );
  const fresh = useFresh(root ? recent.data : undefined);
  const entries = list.data ?? [];
  const open = (e: FileEntry) => (isDir(e) ? onDir(e.path) : openFile({ project, path: e.path, entry: e }));
  const row = (e: FileEntry, title?: string) => (
    <HeldRow
      key={e.path}
      project={project}
      entry={e}
      title={title ?? (isDir(e) ? folder(e.path) : undefined)}
      sub={isDir(e) ? folderSub[e.path] : fileSub(e)}
      lock={e.path === "memory"}
      count={isDir(e) ? e.childCount : undefined}
      highlight={fresh.has(e.path)}
      onClick={() => open(e)}
    />
  );
  if (list.error && !list.data)
    return (
      <div className="fempty" data-testid="files-failed">
        <b>Couldn’t load Files</b>
        <span className="l2">{list.error}</span>
      </div>
    );
  if (!list.data) return null;
  if (!entries.length)
    return (
      <div className="fempty" data-testid="files-empty">
        No files yet
      </div>
    );
  if (dir === "memory") {
    const m = memory(entries);
    return (
      <div className="col fgroups" data-testid="files-folder">
        <div className="fro l2">
          <Icon name="lock" size="xs" /> Read only
        </div>
        {m.known.length > 0 && <Group>{m.known.map((e) => row(e, memoryNames[e.path]))}</Group>}
        {m.other.length > 0 && <Group>{m.other.map((e) => row(e))}</Group>}
      </div>
    );
  }
  if (!root)
    return (
      <div className="col fgroups" data-testid="files-folder">
        <Group>{ordered(entries).map((e) => row(e))}</Group>
      </div>
    );
  const folders = rootFolders(entries);
  const files = rootFiles(entries);
  const trash = entries.find((e) => e.path === ".trash");
  const rec = recent.data ?? [];
  return (
    <div className="col fgroups" data-testid="files-root">
      {rec.length > 0 && <Group head="Recent">{rec.map((e) => row(e))}</Group>}
      {folders.length > 0 && <Group head="Folders">{folders.map((e) => row(e))}</Group>}
      {files.length > 0 && <Group>{files.map((e) => row(e))}</Group>}
      {trash && (
        <Group>
          <FileRow
            project={project}
            entry={trash}
            title="Recently Deleted"
            count={trash.childCount}
            testId="files-deleted"
            onClick={() => onDir(".trash")}
          />
        </Group>
      )}
    </div>
  );
}
