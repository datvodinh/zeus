// Project > Files: the project's files (Recent, folders, Recently Deleted, search), and Open in Editor when a worker
// offers VS Code: the editor page opens the agents' own trees there.
import { Icon } from "@app/ui";
import { useState } from "react";
import { ArtifactTabs } from "../../components/chrome/ArtifactTabs.tsx";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { folder, parent } from "../../components/files/words.ts";
import { useLoad } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useWide } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";
import { FileSearch } from "./FileSearch.tsx";
import { FolderList } from "./FolderList.tsx";
import { Trash } from "./Trash.tsx";

export function FilesScreen({ project }: { project: string }) {
  const wide = useWide();
  const { projects } = useProjects();
  const p = projects.find((x) => x.id === project);
  // The folder shown: "" is the root, ".trash" Recently Deleted, otherwise its path.
  const [dir, setDir] = useState("");
  const [searching, setSearching] = useState(false);
  // A worker can show an editor now: its daemon has one and it is on.
  const machines = useLoad((c) => c.call("machineList", {}, "machines"), []);
  const editor = (machines.data?.machines ?? []).some((m) => m.editor && m.online && m.status === "approved");
  const up = dir.includes("/") ? parent(dir) : "";
  return (
    <div>
      <Tbar
        title={wide ? (p?.name ?? "") : "Artifacts"}
        sub={wide ? "Artifacts" : undefined}
        left={!wide && <Back to={`/p/${project}`} />}
        right={<ArtifactTabs project={project} on="Files" />}
      />
      {editor && (
        <div className="row edwhere" data-testid="files-where">
          <button type="button" onClick={() => navigate(`/p/${project}/editor`)} data-testid="files-editor">
            Open in Editor
          </button>
        </div>
      )}
      <div className="col vs fpage" data-testid="files-list">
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
