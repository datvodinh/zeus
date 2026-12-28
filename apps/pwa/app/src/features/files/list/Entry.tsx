import type { FileEntry } from "@app/protocol";
import type { ReactNode } from "react";
import { FileRow } from "../../../components/files/FileRow.tsx";
import { iconOf } from "../../../components/files/kind.ts";
import { folder, isDir, madeAt, madeBy } from "../../../components/files/words.ts";
import { useHold } from "../../../components/menu/useHold.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { useProjectName } from "../../../hooks/useProjectName.ts";
import { openFile } from "../../../lib/fileOpen.ts";
import { count } from "../../../lib/format.ts";
import { navigate } from "../../../lib/router.ts";
import { folderPath } from "./folderPath.ts";
import { fileMenu } from "./menu.ts";

const trash = ".trash";

function idOf(e: FileEntry): string {
  if (e.path === trash) return "files-deleted";
  if (isDir(e)) return "file-folder";
  return e.conflictOf ? "file-conflict" : "file-row";
}

export function Entry({
  project,
  e,
  title,
  line,
  fresh,
  testId = idOf(e),
}: {
  project: string;
  e: FileEntry;
  title?: string;
  line?: ReactNode;
  fresh?: boolean;
  testId?: string;
}) {
  const c = useClient();
  const made = useProjectName(project);
  const dir = isDir(e);
  const open = () =>
    dir ? navigate(folderPath(project, e.path)) : openFile({ project, path: e.path, entry: e });
  const hold = useHold(() => (e.path === trash ? null : fileMenu(c, project, e, open)));
  return (
    <FileRow
      hold={hold}
      icon={e.path === trash ? "trash" : dir ? "folder" : iconOf(e.path, e.mime)}
      name={title ?? (dir ? folder(e.path) : e.name)}
      line={line ?? (dir ? count(e.childCount, "file") : madeBy(e, made))}
      at={madeAt(e)}
      fresh={fresh}
      onClick={open}
      testId={testId}
      path={e.path}
    />
  );
}
