import type { FileEntry } from "@app/protocol";
import { Sheet } from "@app/ui";
import { useState } from "react";
import { useLoad } from "../../hooks/useClient.ts";
import { count } from "../../lib/format.ts";
import { PlainRow } from "../files/FileCard.tsx";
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
  const [prefix, setPrefix] = useState("");
  const list = useLoad((c) => c.call("filesList", { project, prefix }, "files"), [project, prefix]);
  const all = (list.data?.files ?? []).filter((e) => e.path !== ".trash");
  return (
    <Sheet
      title={folder(prefix)}
      onClose={onClose}
      onBack={prefix ? () => setPrefix(parent(prefix)) : undefined}
      tall
      testId="pick-sheet"
    >
      <div className="bare">
        {all.map((e) => (
          <PlainRow
            key={e.path}
            name={isDir(e) ? folder(e.path) : e.name}
            by={isDir(e) ? count(e.childCount, "file") : madeBy(e)}
            at={madeAt(e)}
            onClick={() => (isDir(e) ? setPrefix(e.path) : onPick(e))}
            testId={isDir(e) ? "file-folder" : "file-row"}
            path={e.path}
          />
        ))}
        {list.data && all.length === 0 && <p className="t-sub t2 nohits">No files here yet</p>}
      </div>
    </Sheet>
  );
}
