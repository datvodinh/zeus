import type { FileEntry } from "@app/protocol";
import { Sheet } from "@app/ui";
import { useState } from "react";
import { useLoad } from "../../hooks/useClient.ts";
import { FileRow } from "../files/FileRow.tsx";
import { fileSub, folder, isDir, parent } from "../files/words.ts";

/** Project Files from the composer's plus: the project's folders one at a time; a file goes in the tray. */
export function PickSheet({
  project,
  onPick,
  onClose,
}: {
  project: string;
  onPick: (e: FileEntry) => void;
  onClose: () => void;
}) {
  const [prefix, setPrefix] = useState("");
  const list = useLoad((c) => c.call("filesList", { project, prefix }, "files"), [project, prefix]);
  const all = (list.data?.files ?? []).filter((e) => e.path !== ".trash");
  return (
    <Sheet title={prefix ? folder(prefix) : "Project Files"} onClose={onClose}>
      <div className="col pick" data-testid="pick-sheet">
        <div className="fgrp">
          {prefix && (
            <button type="button" className="frow fup" onClick={() => setPrefix(parent(prefix))}>
              <span className="fname">Back</span>
            </button>
          )}
          {all.map((e) => (
            <FileRow
              key={e.path}
              project={project}
              entry={e}
              title={isDir(e) ? folder(e.path) : undefined}
              sub={isDir(e) ? undefined : fileSub(e)}
              count={isDir(e) ? e.childCount : undefined}
              onClick={() => (isDir(e) ? setPrefix(e.path) : onPick(e))}
            />
          ))}
          {list.data && all.length === 0 && <div className="frow l3">No files here yet</div>}
        </div>
      </div>
    </Sheet>
  );
}
