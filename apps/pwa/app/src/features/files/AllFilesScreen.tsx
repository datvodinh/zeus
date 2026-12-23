import { lookOf } from "@app/ui";
import { useState } from "react";
import { MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { folder, isDir, parent, readOnly } from "../../components/files/words.ts";
import { AddFile } from "../../components/upload/AddFile.tsx";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useLoad } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { navigate } from "../../lib/router.ts";
import { Entry } from "./list/Entry.tsx";
import { FileSearch } from "./list/FileSearch.tsx";
import { memory, memoryNames, ordered, rootFiles, rootFolders } from "./list/order.ts";
import { Results } from "./list/Results.tsx";
import { Trash } from "./list/Trash.tsx";
import { listFiles, useLiveFiles } from "./useFiles.ts";

const MANY = 8;

export const folderPath = (project: string, dir: string) =>
  `/p/${project}/files/all${dir ? `/${encodeURIComponent(dir)}` : ""}`;

export function AllFilesScreen({ project, dir = "" }: { project: string; dir?: string }) {
  const wide = useWideWindow();
  const p = useProjects().projects.find((x) => x.id === project);
  const machines = useLoad((c) => c.call("machineList", {}, "machines"), []);
  const editor = (machines.data?.machines ?? []).some((m) => m.editor && m.online && m.status === "approved");
  const root = !dir;
  return (
    <Page
      kind="list"
      testId="files-page"
      back={root ? `/p/${project}/files` : folderPath(project, parent(dir))}
      title={root && !wide && p ? p.name : folder(dir)}
      face={root && !wide && p ? lookOf(p.id, p.avatar) : undefined}
      right={
        <>
          {root && editor && (
            <MoreMenu
              testId="files-more"
              items={[
                {
                  label: "Open in Editor",
                  onClick: () => navigate(`/p/${project}/editor`),
                  testId: "files-editor",
                },
              ]}
            />
          )}
          {!readOnly({ path: dir }) && dir !== ".trash" && <AddFile project={project} dir={dir} />}
        </>
      }
    >
      {dir === ".trash" ? <Trash project={project} /> : <Folder project={project} dir={dir} />}
    </Page>
  );
}

function Folder({ project, dir }: { project: string; dir: string }) {
  const [q, setQ] = useState("");
  const list = useLiveFiles(project, (c) => listFiles(c, project, { prefix: dir }), [dir]);
  const all = list.data;
  if (!all)
    return (
      list.error && (
        <Nothing words="Couldn’t load Files" mood="error" size={128} testId="files-failed">
          <p className="t-sub t2">{list.error}</p>
        </Nothing>
      )
    );
  const row = (path: string, title?: string) => {
    const e = all.find((x) => x.path === path);
    return e && <Entry key={path} project={project} e={e} as="row" title={title} />;
  };
  if (dir === "memory") {
    const { known, other } = memory(all);
    return (
      <div className="bare" data-testid="files-folder">
        {known.map((e) => row(e.path, memoryNames[e.path]))}
        {other.map((e) => row(e.path))}
      </div>
    );
  }
  if (dir)
    return all.length ? (
      <div className="bare" data-testid="files-folder">
        {ordered(all).map((e) => row(e.path))}
      </div>
    ) : (
      <Nothing words="Nothing in this folder" item="books" size={128} testId="files-empty" />
    );
  const files = rootFiles(all);
  const inside = all.reduce((n, e) => n + (isDir(e) ? e.childCount : 1), 0);
  return (
    <div data-testid="files-root">
      {inside > MANY && (
        <SearchField value={q} onChange={setQ} placeholder="Search Files" testId="files-search" />
      )}
      {q.trim() ? (
        <FileSearch project={project} q={q.trim()} />
      ) : (
        <div className="bare">
          {rootFolders(all).map((e) => row(e.path))}
          {files.length > 0 && <h2 className="sec">Files</h2>}
          {files.map((e) => row(e.path))}
          <Results project={project} />
          {all.some((e) => e.path === ".trash") && <div className="apart">{row(".trash")}</div>}
          {all.length === 0 && <Nothing words="No files yet" item="books" size={128} testId="files-empty" />}
        </div>
      )}
    </div>
  );
}
