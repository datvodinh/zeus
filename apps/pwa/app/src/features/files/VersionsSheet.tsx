import { Icon, Sheet } from "@app/ui";
import { line, size, when, who } from "../../components/files/words.ts";
import { useLoad } from "../../hooks/useClient.ts";

/** Every version of a file, newest first (FileSheets.swift, FileVersionsSheet); one opens in the viewer. */
export function VersionsSheet({
  project,
  path,
  current,
  onOpen,
  onClose,
}: {
  project: string;
  path: string;
  current: number;
  onOpen: (version: number) => void;
  onClose: () => void;
}) {
  const r = useLoad((c) => c.call("fileVersions", { project, path }, "fileVersions"), [project, path]);
  const list = r.data?.versions ?? [];
  return (
    <Sheet title="Versions" onClose={onClose}>
      <div className="col" data-testid="file-versions-sheet">
        {r.error && <p className="err">{r.error}</p>}
        {r.data && list.length === 0 && <p className="fempty">Only this version</p>}
        {list.length > 0 && (
          <div className="fgrp">
            {list.map((v) => (
              <button
                type="button"
                key={v.version}
                className="frow"
                onClick={() => onOpen(v.version)}
                data-testid="file-version"
              >
                <span className="ftext">
                  <span className="fname">
                    <span className="mono">v{v.version}</span>
                    {v.version === current && <span className="l2 fcur">Current</span>}
                  </span>
                  <span className="fsub">
                    {line([who(v.by), when(Number(v.atMs)), size(Number(v.size))])}
                  </span>
                </span>
                <Icon name="chevR" size="s" className="fchev" />
              </button>
            ))}
          </div>
        )}
      </div>
    </Sheet>
  );
}
