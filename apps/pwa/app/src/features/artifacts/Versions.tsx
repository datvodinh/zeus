import type { ArtifactVersionInfo } from "@app/protocol";
import { Icon, Sheet } from "@app/ui";
import { useEffect, useRef } from "react";
import { useLoad } from "../../hooks/useClient.ts";
import { mark } from "../../lib/format.ts";

/** An artifact's versions, newest first: the note, the newest marked Latest, who made it and when; one opens. */
function VersionList({
  project,
  name,
  live,
  shown,
  onPick,
}: {
  project: string;
  name: string;
  live: number;
  shown: number;
  onPick: (v: ArtifactVersionInfo) => void;
}) {
  const r = useLoad(
    (c) => c.call("artifactVersions", { project, name }, "artifactVersions"),
    [project, name, live],
  );
  const list = r.data?.versions ?? [];
  return (
    <div className="kvlist" data-testid="artifact-versions">
      {r.error && <p className="kerr">{r.error}</p>}
      {list.map((v) => (
        <button
          type="button"
          key={v.version}
          className={v.version === shown ? "kvrow on" : "kvrow"}
          aria-current={v.version === shown}
          onClick={() => onPick(v)}
          data-testid="artifact-version-row"
        >
          <span className="kvn mono">v{v.version}</span>
          <span className="kvt">
            <b>{v.note || v.title}</b>
            <small>
              {[v.version === live ? "Latest" : "", mark(Number(v.createdMs)), v.threadTitle]
                .filter(Boolean)
                .join(" · ")}
            </small>
          </span>
          {v.version === shown && <Icon name="check" size="s" />}
        </button>
      ))}
    </div>
  );
}

type Props = Parameters<typeof VersionList>[0] & { onClose: () => void };

/** The version menu under the title, on the Mac's sizes. */
export function VersionsMenu({ onClose, ...list }: Props) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const down = (e: PointerEvent) => {
      if (!ref.current?.contains(e.target as Node)) onClose();
    };
    const key = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    const t = setTimeout(() => window.addEventListener("pointerdown", down, true), 0);
    window.addEventListener("keydown", key);
    return () => {
      clearTimeout(t);
      window.removeEventListener("pointerdown", down, true);
      window.removeEventListener("keydown", key);
    };
  }, [onClose]);
  return (
    <div className="kvmenu glass" role="dialog" aria-label="Versions" ref={ref}>
      <div className="kvhead">
        <b>Versions</b>
        <button type="button" className="gbtn" aria-label="Close" onClick={onClose}>
          <Icon name="x" size="xs" />
        </button>
      </div>
      <VersionList {...list} />
    </div>
  );
}

/** The version list as a sheet, on the iPhone's sizes. */
export function VersionsSheet({ onClose, ...list }: Props) {
  return (
    <Sheet title="Versions" detent="partial" onClose={onClose}>
      <VersionList {...list} />
    </Sheet>
  );
}
