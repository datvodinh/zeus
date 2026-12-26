import type { FileEntry } from "@app/protocol";
import { Rows, Sheet } from "@app/ui";
import { listFiles } from "../../../components/files/useFiles.ts";
import { parent } from "../../../components/files/words.ts";
import { PickRow } from "../../../components/form/PickRow.tsx";
import { useLoad } from "../../../hooks/useClient.ts";

export function folders(all: FileEntry[]): string[] {
  const set = new Set<string>();
  for (const f of all) {
    if (f.path.startsWith(".trash/") || f.path.startsWith("memory/")) continue;
    for (let d = parent(f.path); d; d = parent(d)) set.add(d);
  }
  return [...set].toSorted((a, b) => a.localeCompare(b, undefined, { sensitivity: "base" }));
}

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
  const { data } = useLoad((c) => listFiles(c, project, { recursive: true }), [project]);
  const here = parent(path);
  return (
    <Sheet title="Move" onClose={onClose} testId="file-move-sheet">
      <Rows>
        {["", ...folders(data ?? [])].map((d) => (
          <PickRow
            key={d || "/"}
            label={d || "Files"}
            on={d === here}
            onPick={() => (d === here ? onClose() : onMove(d))}
            testId="file-move-to"
          />
        ))}
      </Rows>
    </Sheet>
  );
}
