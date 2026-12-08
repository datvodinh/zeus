import type { ChangedFile } from "@app/protocol";
import { counts, splitPath } from "../../lib/git.ts";

export function FileRows({
  files,
  onOpen,
  onExpand,
}: {
  files: ChangedFile[];
  onOpen: (f: ChangedFile) => void;
  onExpand?: (f: ChangedFile) => void;
}) {
  return (
    <div className="gwellr" data-testid="files">
      {files.map((f) => {
        const { name, dir } = splitPath(f.path);
        return (
          <button
            type="button"
            className="gfile"
            key={f.path}
            onClick={() => onOpen(f)}
            onDoubleClick={() => onExpand?.(f)}
            data-testid="file"
          >
            <span className="tx">
              <span className="fn">{name}</span>
              {dir && (
                <span className="fd">
                  <bdi>{dir}</bdi>
                </span>
              )}
            </span>
            <span className="mono l2 ct">{counts(f)}</span>
          </button>
        );
      })}
    </div>
  );
}
