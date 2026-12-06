// Project > Artifacts > Files: VS Code on a worker that offers it, or the project's folder, one level at a time
// (a file opens in a new tab).
import { Icon } from "@app/ui";
import { useState } from "react";
import { ArtifactTabs } from "../../components/chrome/ArtifactTabs.tsx";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { EditorFrame } from "../../components/editor/EditorFrame.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useWide } from "../../hooks/useWide.ts";
import { dayTime } from "../../lib/format.ts";

function sizeWord(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(0)} KB`;
  return `${(n / 1024 / 1024).toFixed(1)} MB`;
}

export function FilesScreen({ project }: { project: string }) {
  const wide = useWide();
  const { projects } = useProjects();
  const p = projects.find((x) => x.id === project);
  // The folder shown: "" is the top, otherwise a path that ends in "/".
  const [prefix, setPrefix] = useState("");
  const files = useLoad((c) => c.call("filesList", { project, prefix }, "files"), [project, prefix]);
  const list = files.data?.files ?? [];
  const up = prefix.replace(/[^/]+\/$/, "");
  // The workers that can show an editor now: their daemon has one, they are on, and they are not production.
  const machines = useLoad((c) => c.call("machineList", {}, "machines"), []);
  const editors = (machines.data?.machines ?? []).filter(
    (m) => m.editor && m.online && m.status === "approved" && m.env !== "prod",
  );
  // Where Files looks: "" is the project's folder, otherwise the worker whose editor is shown.
  const [where, setWhere] = useState("");
  const on = editors.find((m) => m.id === where);
  return (
    <div className={on ? "edpage" : undefined}>
      <Tbar
        title={wide ? (p?.name ?? "") : "Artifacts"}
        sub={wide ? "Artifacts" : undefined}
        left={!wide && <Back to={`/p/${project}`} />}
        right={<ArtifactTabs project={project} on="Files" />}
      />
      {wide && editors.length > 0 && (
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
      <div
        className="col vs"
        style={{
          padding: wide ? "6px 24px 24px" : "0 16px 120px",
          gap: 10,
          display: on ? "none" : undefined,
        }}
      >
        <div className="row t-fn l2" style={{ gap: 6 }} data-testid="files-path">
          <button type="button" onClick={() => setPrefix("")}>
            {p?.name ?? "Project"}
          </button>
          {prefix && <span className="mono">/ {prefix.slice(0, -1)}</span>}
        </div>
        <div className="mgrp" data-testid="files-list">
          {prefix && (
            <button type="button" className="mcell" style={{ width: "100%" }} onClick={() => setPrefix(up)}>
              <Icon name="chevL" size="s" />
              <span>Up</span>
            </button>
          )}
          {list.map((f) =>
            f.kind === "dir" ? (
              <button
                type="button"
                key={f.path}
                className="mcell"
                style={{ width: "100%", textAlign: "left" }}
                onClick={() => setPrefix(`${f.path.replace(/\/$/, "")}/`)}
                data-testid="file-row"
              >
                <Icon name="box" size="s" />
                <span>{f.name}</span>
                <span className="v">
                  {f.childCount} {f.childCount === 1 ? "file" : "files"}
                </span>
              </button>
            ) : (
              <a
                key={f.path}
                className="mcell"
                href={`/v1/files/${encodeURIComponent(project)}/raw?path=${encodeURIComponent(f.path)}`}
                target="_blank"
                rel="noreferrer"
                data-testid="file-row"
              >
                <Icon name="doc" size="s" />
                <span>{f.name}</span>
                <span className="v">
                  {f.by?.threadTitle ? `${f.by.threadTitle} · ` : ""}
                  {sizeWord(Number(f.size))} · {dayTime(Number(f.modifiedMs))}
                </span>
              </a>
            ),
          )}
          {files.data && list.length === 0 && (
            <div className="mcell l3" data-testid="files-empty">
              No files here yet
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
