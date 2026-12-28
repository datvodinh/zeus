import type { FileEntry } from "@app/protocol";
import { Sheet } from "@app/ui";
import { useState } from "react";
import { useProjectName } from "../../hooks/useProjectName.ts";
import { count } from "../../lib/format.ts";
import { FileGroup } from "../files/FileGroup.tsx";
import { FileRow } from "../files/FileRow.tsx";
import { iconOf } from "../files/kind.ts";
import { ordered, recent, rootFiles, rootFolders } from "../files/order.ts";
import { newest, useLiveFiles } from "../files/useFiles.ts";
import { folder, isDir, madeAt, madeBy, parent } from "../files/words.ts";

export function PickSheet({
  project,
  onPick,
  onClose,
}: {
  project: string;
  onPick: (e: FileEntry) => void;
  onClose: () => void;
}) {
  const name = useProjectName(project);
  const [prefix, setPrefix] = useState("");
  const list = useLiveFiles(project, { prefix });
  const newer = useLiveFiles(project, prefix ? undefined : newest);
  const waits = !newer.data && !newer.error;
  const all = list.data?.filter((e) => e.path !== ".trash");
  const row = (e: FileEntry, testId: string) => (
    <FileRow
      key={e.path}
      icon={isDir(e) ? "folder" : iconOf(e.path, e.mime)}
      name={isDir(e) ? folder(e.path) : e.name}
      line={isDir(e) ? count(e.childCount, "file") : madeBy(e, name)}
      at={madeAt(e)}
      onClick={() => (isDir(e) ? setPrefix(e.path) : onPick(e))}
      testId={isDir(e) ? "file-folder" : testId}
      path={e.path}
    />
  );
  return (
    <Sheet
      title={folder(prefix)}
      onClose={onClose}
      onBack={prefix ? () => setPrefix(parent(prefix)) : undefined}
      tall
      testId="pick-sheet"
    >
      {all && !waits && (
        <div className="bare">
          {prefix ? (
            ordered(all).map((e) => row(e, "file-row"))
          ) : (
            <>
              <FileGroup words="Recent" files={recent(newer.data ?? [])} row={(e) => row(e, "file-recent")} />
              <FileGroup words="Folders" files={rootFolders(all)} row={(e) => row(e, "file-folder")} />
              <FileGroup words="Files" files={rootFiles(all)} row={(e) => row(e, "file-row")} />
            </>
          )}
          {all.length === 0 && <p className="t-sub t2 nohits">No files here yet</p>}
        </div>
      )}
    </Sheet>
  );
}
