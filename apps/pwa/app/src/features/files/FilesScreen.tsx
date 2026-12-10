// Project > Files: the project's files (Recent, folders, Recently Deleted, search), or VS Code on a worker that
// offers it.
import { Icon } from "@app/ui";
import { useState } from "react";
import { ArtifactTabs } from "../../components/chrome/ArtifactTabs.tsx";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { EditorFrame } from "../../components/editor/EditorFrame.tsx";
import { folder, parent } from "../../components/files/words.ts";
import { AddFile } from "../../components/upload/AddFile.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { usePlace } from "../../hooks/usePlace.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useWide } from "../../hooks/useWide.ts";
import { FileSearch } from "./FileSearch.tsx";
import { FolderList } from "./FolderList.tsx";
import { Trash } from "./Trash.tsx";

export function FilesScreen({ project }: { project: string }) {
  const wide = useWide();
  // In the Overview its own plus is Add File.
  const embedded = usePlace() === "embedded";
  const { projects } = useProjects();
  const p = projects.find((x) => x.id === project);
  // The folder shown: "" is the root, ".trash" Recently Deleted, otherwise its path.
  const [dir, setDir] = useState("");
  const [searching, setSearching] = useState(false);
  // The workers that can show an editor now: their daemon has one and they are on.
  const machines = useLoad((c) => c.call("machineList", {}, "machines"), []);
  const editors = (machines.data?.machines ?? []).filter(
    (m) => m.editor && m.online && m.status === "approved",
  );
  // Where Files looks: "" is the project's folder, otherwise the worker whose editor is shown.
  const [where, setWhere] = useState("");
  const on = editors.find((m) => m.id === where);
  const up = dir.includes("/") ? parent(dir) : "";
  return (
    <div className={on ? "edpage" : undefined}>
      <Tbar
        title={wide ? (p?.name ?? "") : "Artifacts"}
        sub={wide ? "Artifacts" : undefined}
        left={!wide && <Back to={`/p/${project}`} />}
        right={<ArtifactTabs project={project} on="Files" />}
      />
      {editors.length > 0 && (
        <div className="row edwhere" data-testid="files-where">
          <button type="button" className={on ? "" : "on"} onClick={() => setWhere("")}>
            Project Folder
          </button>
          {editors.map((m) => (
            <button
              type="button"
              key={m.id}
              className={on?.id === m.id ? "on" : ""}
              onClick={() => setWhere(m.id)}
              data-testid="files-editor"
            >
              VS Code on {m.name}
            </button>
          ))}
        </div>
      )}
      {on && <EditorFrame key={on.id} machine={on.id} project={project} />}
      <div className="col vs fpage" style={{ display: on ? "none" : undefined }} data-testid="files-list">
        {searching ? (
          <FileSearch project={project} onClose={() => setSearching(false)} />
        ) : (
          <>
            <div className="row fhead" data-testid="files-path">
              {dir && (
                <button type="button" className="fback" aria-label="Up" onClick={() => setDir(up)}>
                  <Icon name="chevL" size="s" />
                </button>
              )}
              <button type="button" className="fcrumb" onClick={() => setDir("")}>
                {p?.name ?? "Project"}
              </button>
              {dir && <span className="fcrumb l2">/ {folder(dir)}</span>}
              <span className="sp" />
              {!dir && (
                <button
                  type="button"
                  className="gbtn glass"
                  aria-label="Search Files"
                  onClick={() => setSearching(true)}
                  data-testid="files-search"
                >
                  <Icon name="search" size="s" />
                </button>
              )}
              {!embedded && !dir && <AddFile project={project} />}
            </div>
            {dir === ".trash" ? (
              <Trash project={project} />
            ) : (
              <FolderList key={dir} project={project} dir={dir} onDir={setDir} />
            )}
          </>
        )}
      </div>
    </div>
  );
}
