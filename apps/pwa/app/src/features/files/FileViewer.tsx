import type { FileEntry } from "@app/protocol";
import { FileIcon, fileGlyph, Icon } from "@app/ui";
import { useEffect, useState } from "react";
import {
  base,
  line,
  parent,
  rawURL,
  readOnly,
  size,
  trail,
  when,
  who,
} from "../../components/files/words.ts";
import { openMenu } from "../../components/menu/menu.ts";
import { uploads } from "../../components/upload/uploads.ts";
import { useClient } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { closeFile, type FileOpen, useOpenFile } from "../../lib/fileOpen.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { ImageDoc, MarkdownDoc, PdfDoc, TextDoc } from "./FileDocs.tsx";
import { MoveSheet } from "./MoveSheet.tsx";
import { RenameSheet } from "./RenameSheet.tsx";
import { extOf, useRaw } from "./raw.ts";
import { listFiles } from "./useFiles.ts";
import { VersionsSheet } from "./VersionsSheet.tsx";

/** Shows the file the app asked to open, over the window. */
export function FileHost() {
  const f = useOpenFile();
  if (!f) return null;
  return <FileViewer key={`${f.project}:${f.path}:${f.version ?? 0}:${f.line ?? 0}`} target={f} />;
}

type Over = "versions" | "move" | "rename" | null;

// Copies FileViewer.swift: a file over the window rather than a new tab, so Versions, Move and Ask in Chat stay here.
export function FileViewer({ target }: { target: FileOpen }) {
  const c = useClient();
  const project = target.project;
  const [entry, setEntry] = useState<FileEntry | undefined>(target.entry);
  const [version, setVersion] = useState(target.version ?? 0);
  const [over, setOver] = useState<Over>(null);
  const [busy, setBusy] = useState(false);
  const path = entry?.path ?? target.path;
  const name = base(path);
  const { raw, err, retry } = useRaw(project, path, version);
  const deleted = path.startsWith(".trash/");
  // A project with a repository keeps its history in git: no kept versions, and a delete is for good.
  const inGit = !!useProjects().projects.find((x) => x.id === project)?.repository;
  const conflict = !!entry?.conflictOf;
  const locked = readOnly({ path, readOnly: entry?.readOnly });
  useEffect(() => {
    if (entry) return;
    let live = true;
    listFiles(c, project, { prefix: parent(target.path) })
      .then((l) => live && setEntry(l.find((e) => e.path === target.path)))
      .catch(() => {});
    return () => {
      live = false;
    };
  }, [c, project, target.path, entry]);
  useEffect(() => {
    if (over) return;
    const k = (e: KeyboardEvent) => e.key === "Escape" && closeFile();
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [over]);

  const v = version > 0 ? version : (entry?.version ?? 0);
  const status = entry
    ? line([
        ...(conflict ? ["Conflict copy", who(entry.by)] : [who(entry.by)]),
        trail(path),
        v > 1 ? `v${v}` : "",
        when(Number(entry.modifiedMs)),
        size(Number(entry.size)),
      ])
    : "";

  const act = async (f: () => Promise<void>) => {
    setBusy(true);
    try {
      await f();
    } catch (e) {
      toast((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const move = (to: string, renamed: boolean) =>
    act(async () => {
      setOver(null);
      setEntry(await c.call("fileMove", { project, from: path, to }, "file"));
      toast(renamed ? "Renamed" : "Moved");
    });
  const remove = () =>
    act(async () => {
      await c.request("fileDelete", { project, path });
      closeFile();
      if (inGit) {
        toast("Deleted");
        return;
      }
      toast("Deleted", "Undo", () => {
        void c.request("fileRestore", { project, path }).catch((e: Error) => toast(e.message));
      });
    });
  const resolve = (keep: "copy" | "original") =>
    act(async () => {
      await c.call("conflictResolve", { project, copyPath: path, keep }, "file");
      closeFile();
      toast(keep === "copy" ? "Using the copy" : "Copy deleted");
    });
  const ask = () => {
    uploads.reference(project, path, Number(entry?.size ?? 0), entry?.mime ?? "");
    closeFile();
    navigate(`/p/${project}`);
  };
  const download = () => {
    const a = document.createElement("a");
    a.href = rawURL(project, path, version);
    a.download = name;
    a.click();
  };
  const more = (el: HTMLElement) => {
    const r = el.getBoundingClientRect();
    const edit = !locked && !deleted;
    openMenu({
      x: r.right,
      y: r.bottom,
      anchor: r,
      touch: false,
      testId: "file-more-menu",
      items: [
        ...(deleted || inGit
          ? []
          : [
              {
                label: "Versions",
                icon: "clock" as const,
                onSelect: () => setOver("versions"),
                testId: "file-versions",
              },
            ]),
        ...(edit
          ? [
              {
                label: "Rename",
                icon: "pencil" as const,
                onSelect: () => setOver("rename"),
                testId: "file-rename",
              },
              {
                label: "Move",
                icon: "folder" as const,
                onSelect: () => setOver("move"),
                testId: "file-move",
              },
            ]
          : []),
        { label: "Download", icon: "download", onSelect: download, testId: "file-download" },
        ...(edit
          ? [
              {
                label: "Delete",
                icon: "trash" as const,
                danger: true,
                divider: true,
                onSelect: () => void remove(),
                testId: "file-delete",
              },
            ]
          : []),
      ],
    });
  };

  return (
    <div className="fviewer" role="dialog" aria-label={name} data-testid="file-viewer">
      <div className="fvbar">
        <button
          type="button"
          className="gbtn glass"
          aria-label="Close"
          onClick={closeFile}
          data-testid="file-close"
        >
          <Icon name="x" size="s" />
        </button>
        <b className="fvname">{name}</b>
        <button
          type="button"
          className="gbtn glass"
          aria-label="More"
          onClick={(e) => more(e.currentTarget)}
          data-testid="file-more"
        >
          <Icon name="more" size="s" />
        </button>
      </div>
      <div className="fvstatus l2" data-testid="file-status">
        {conflict && <Icon name="copy" size="xs" />}
        {status}
      </div>
      <div className="fvbody">
        {err ? (
          <div className="fempty">
            <b>Couldn’t open {name}</b>
            <span className="l2">{err}</span>
            <button type="button" className="mbtn" onClick={retry} data-testid="try-again">
              Try Again
            </button>
          </div>
        ) : !raw ? null : raw.kind === "markdown" ? (
          <MarkdownDoc text={raw.text} line={target.line} />
        ) : raw.kind === "text" ? (
          <TextDoc text={raw.text} line={target.line} />
        ) : raw.kind === "pdf" ? (
          <PdfDoc src={raw.url} name={name} />
        ) : raw.kind === "image" ? (
          <ImageDoc src={raw.url} name={name} />
        ) : (
          <div className="fempty" data-testid="file-no-preview">
            <FileIcon glyph={fileGlyph(name)} side={88} />
            <b>No preview for .{extOf(name) || "file"}</b>
          </div>
        )}
      </div>
      <div className="fvfoot">
        {conflict ? (
          <>
            <button
              type="button"
              className="mbtn lg"
              disabled={busy}
              onClick={() => void resolve("original")}
              data-testid="file-delete-copy"
            >
              Delete Copy
            </button>
            <button
              type="button"
              className="mbtn pri lg"
              disabled={busy}
              onClick={() => void resolve("copy")}
              data-testid="file-use-copy"
            >
              Use This One
            </button>
          </>
        ) : (
          !deleted && (
            <button type="button" className="mbtn lg" disabled={busy} onClick={ask} data-testid="file-ask">
              Ask in Chat
            </button>
          )
        )}
      </div>
      {over === "versions" && (
        <VersionsSheet
          project={project}
          path={path}
          current={entry?.version ?? 0}
          onClose={() => setOver(null)}
          onOpen={(n) => {
            setOver(null);
            setVersion(n === entry?.version ? 0 : n);
          }}
        />
      )}
      {over === "move" && (
        <MoveSheet
          project={project}
          path={path}
          onClose={() => setOver(null)}
          onMove={(d) => void move(d ? `${d}/${name}` : name, false)}
        />
      )}
      {over === "rename" && (
        <RenameSheet
          name={name}
          onClose={() => setOver(null)}
          onRename={(n) => void move(parent(path) ? `${parent(path)}/${n}` : n, true)}
        />
      )}
    </div>
  );
}
