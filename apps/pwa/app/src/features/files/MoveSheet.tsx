import type { FileEntry } from "@app/protocol";
import { FileIcon, Icon, Sheet } from "@app/ui";
import { parent } from "../../components/files/words.ts";
import { useLoad } from "../../hooks/useClient.ts";
import { listFiles } from "./useFiles.ts";

/** Every folder that holds a file, outside Recently Deleted and Memory, A to Z. */
export function folders(all: FileEntry[]): string[] {
  const set = new Set<string>();
  for (const f of all) {
    if (f.path.startsWith(".trash/") || f.path.startsWith("memory/")) continue;
    for (let d = parent(f.path); d; d = parent(d)) set.add(d);
  }
  return [...set].toSorted((a, b) => a.localeCompare(b, undefined, { sensitivity: "base" }));
}

/** The project's folders to move a file into (FileSheets.swift, FileMoveSheet); its own folder is ticked. */
export function MoveSheet({
  project,
  path,
  onMove,
  onClose,
}: {
  project: string;
  path: string;
  onMove: (dir: string) => void;
  onClose: () => void;
}) {
  const r = useLoad((c) => listFiles(c, project, { recursive: true }), [project]);
  const here = parent(path);
  const dirs = r.data ? ["", ...folders(r.data)] : [];
  return (
    <Sheet title="Move" onClose={onClose}>
      <div className="fgrp" data-testid="file-move-sheet">
        {dirs.map((d) => (
          <button
            type="button"
            key={d || "/"}
            className="frow"
            disabled={d === here}
            onClick={() => onMove(d)}
            data-testid="file-move-to"
          >
            <FileIcon glyph="folder" />
            <span className="ftext">
              <span className="fname">{d || "Root"}</span>
            </span>
            {d === here && <Icon name="check" size="s" className="l2" />}
          </button>
        ))}
      </div>
    </Sheet>
  );
}
