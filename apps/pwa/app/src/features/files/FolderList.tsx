import type { ArtifactVm } from "@app/client";
import type { FileEntry } from "@app/protocol";
import { type ReactNode, useMemo, useState } from "react";
import { ArtifactItem } from "../../components/artifacts/index.ts";
import { Empty } from "../../components/chrome/Empty.tsx";
import { Listed } from "../../components/chrome/Listed.tsx";
import { More } from "../../components/chrome/More.tsx";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { FileGroup } from "../../components/files/FileGroup.tsx";
import {
  memory,
  memoryNames,
  ordered,
  recent,
  rootFiles,
  rootFolders,
} from "../../components/files/order.ts";
import { newest, useLiveFiles } from "../../components/files/useFiles.ts";
import { isDir } from "../../components/files/words.ts";
import { useHostOff } from "../../hooks/machines/useOff.ts";
import { useView } from "../../hooks/useClient.ts";
import { Entry } from "./list/Entry.tsx";
import { FileSearch } from "./list/FileSearch.tsx";
import { Results } from "./list/Results.tsx";
import { useFresh } from "./list/useFresh.ts";

const MANY = 8;
const SHOWN = 5;
const none: never[] = [];

type Row = (e: FileEntry, title?: string, testId?: string) => ReactNode;

export function FolderList({ project, dir = "" }: { project: string; dir?: string }) {
  const off = useHostOff(project);
  const list = useLiveFiles(project, { prefix: dir });
  const newer = useLiveFiles(project, dir ? undefined : newest);
  const fresh = useFresh(
    useMemo(() => list.data && newer.data && [...list.data, ...newer.data], [list.data, newer.data]),
  );
  const artifacts = useView(dir ? none : [`chat:${project}`], (c) =>
    dir ? none : c.core.artifacts(project),
  );
  if (!list.data && list.error && !off && !artifacts.length)
    return (
      <Nothing words="Couldn’t load Files" mood="error" size={128} testId="files-failed">
        <p className="t-sub t2">{list.error}</p>
      </Nothing>
    );
  const files = list.data ?? (list.error ? none : undefined);
  if (!files || (!newer.data && !newer.error)) return null;
  const row: Row = (e, title, testId) => (
    <Entry key={e.path} project={project} e={e} title={title} fresh={fresh.has(e.path)} testId={testId} />
  );
  if (!dir) {
    const top = recent(newer.data ?? none);
    return <Root project={project} files={files} top={top} artifacts={artifacts} row={row} />;
  }
  if (!files.length)
    return <Nothing words="Nothing in this folder" item="books" size={128} testId="files-empty" />;
  return (
    <div className="bare" data-testid="files-folder">
      {dir === "memory" ? <Memory files={files} row={row} /> : ordered(files).map((e) => row(e))}
    </div>
  );
}

function Memory({ files, row }: { files: FileEntry[]; row: Row }) {
  const { known, other } = memory(files);
  return (
    <>
      {known.map((e) => row(e, memoryNames[e.path]))}
      {other.map((e) => row(e))}
    </>
  );
}

interface RootProps {
  project: string;
  files: FileEntry[];
  top: FileEntry[];
  artifacts: ArtifactVm[];
  row: Row;
}

function Root(root: RootProps) {
  const { project, files, artifacts } = root;
  const [q, setQ] = useState("");
  const inside = files.reduce((n, e) => n + (isDir(e) ? e.childCount : 1), artifacts.length);
  if (!files.length && !artifacts.length)
    return <Empty project={project} item="books" words="No files yet" testId="files-empty" />;
  return (
    <div className="bare" data-testid="files-root">
      {inside > MANY && (
        <SearchField value={q} onChange={setQ} placeholder="Search Files" testId="files-search" />
      )}
      {q.trim() ? <FileSearch project={project} q={q.trim()} artifacts={artifacts} /> : <Whole {...root} />}
    </div>
  );
}

function Whole({ project, files, top, artifacts, row }: RootProps) {
  const [all, setAll] = useState(false);
  const made = artifacts.toSorted((a, b) => b.updatedMs - a.updatedMs);
  const few = !all && made.length > SHOWN + 1;
  const trash = files.find((e) => e.path === ".trash");
  return (
    <>
      <FileGroup words="Recent" files={top} row={(e) => row(e, undefined, "file-recent")} />
      <FileGroup words="Folders" files={rootFolders(files)} row={(e) => row(e)} />
      {made.length > 0 && <Listed words="Artifacts" />}
      {(few ? made.slice(0, SHOWN) : made).map((a) => (
        <ArtifactItem key={a.name} a={a} />
      ))}
      {few && <More count={made.length - SHOWN} onClick={() => setAll(true)} testId="files-more-artifacts" />}
      <FileGroup words="Files" files={rootFiles(files)} row={(e) => row(e)} />
      <Results project={project} />
      {trash && <div className="apart">{row(trash)}</div>}
    </>
  );
}
