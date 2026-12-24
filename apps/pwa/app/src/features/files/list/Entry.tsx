import type { FileEntry } from "@app/protocol";
import type { ReactNode } from "react";
import { FileArt } from "../../../components/files/FileArt.tsx";
import { FileCard, FileLine, PlainRow } from "../../../components/files/FileCard.tsx";
import { folder, isDir, madeAt, madeBy } from "../../../components/files/words.ts";
import { useHold } from "../../../components/menu/useHold.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { openFile } from "../../../lib/fileOpen.ts";
import { count } from "../../../lib/format.ts";
import { navigate } from "../../../lib/router.ts";
import { fileMenu } from "./menu.ts";

export function Entry({
  project,
  e,
  as,
  title,
  line,
  fresh,
  testId,
}: {
  project: string;
  e: FileEntry;
  as: "card" | "line" | "row";
  title?: string;
  line?: ReactNode;
  fresh?: boolean;
  testId?: string;
}) {
  const c = useClient();
  const dir = isDir(e);
  const open = () =>
    dir
      ? navigate(`/p/${project}/files/all/${encodeURIComponent(e.path)}`)
      : openFile({ project, path: e.path, entry: e });
  const hold = useHold(() => (e.path === ".trash" ? null : fileMenu(c, project, e, open)));
  const Made = as === "card" ? FileCard : as === "line" ? FileLine : PlainRow;
  const file = { path: e.path, mime: e.mime, size: Number(e.size), version: e.version };
  return (
    <Made
      hold={hold}
      name={title ?? (dir ? folder(e.path) : e.name)}
      by={dir ? count(e.childCount, "file") : madeBy(e)}
      line={line}
      at={madeAt(e)}
      art={as === "row" ? undefined : <FileArt project={project} file={file} />}
      fresh={fresh}
      onClick={open}
      testId={
        testId ??
        (e.path === ".trash"
          ? "files-deleted"
          : dir
            ? "file-folder"
            : e.conflictOf
              ? "file-conflict"
              : "file-row")
      }
      path={e.path}
    />
  );
}
