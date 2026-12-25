import type { ArtifactVm, ThreadVm } from "@app/client";
import type { FileEntry } from "@app/protocol";
import { type IconName, LiveScreen } from "@app/ui";
import { useRef } from "react";
import { artifactPath, kindIcon } from "../../components/artifacts/index.ts";
import { FileChip } from "../../components/files/FileChip.tsx";
import { iconOf } from "../../components/files/kind.ts";
import { useScreen } from "../../hooks/machines/useScreen.ts";
import { openFile } from "../../lib/fileOpen.ts";
import { navigate } from "../../lib/router.ts";
import { useFits } from "./useFits.ts";

const MOST = 4;

interface Piece {
  key: string;
  icon: IconName;
  name: string;
  open: () => void;
}

const pieceOf = (a: ArtifactVm): Piece => ({
  key: `artifact:${a.name}`,
  icon: kindIcon(a.kind),
  name: a.title,
  open: () => navigate(artifactPath(a.project, a.name)),
});

const fileOf =
  (project: string) =>
  (e: FileEntry): Piece => ({
    key: `file:${e.path}`,
    icon: iconOf(e.path, e.mime),
    name: e.name,
    open: () => openFile({ project, path: e.path, entry: e }),
  });

export function ThreadMade({
  t,
  run,
  artifacts,
  files,
}: {
  t: ThreadVm;
  run?: string;
  artifacts: ArtifactVm[];
  files: FileEntry[];
}) {
  const box = useRef<HTMLDivElement>(null);
  const frame = useScreen(run, !!run);
  const all = [...artifacts.map(pieceOf), ...files.map(fileOf(t.project))];
  const fits = useFits(box, `${run} ${all.map((p) => p.key).join()}`, all.length);
  const shown = Math.min(MOST, fits, all.length);
  return (
    <div className="tmade" ref={box}>
      {run && (
        <button
          type="button"
          className="pic press"
          aria-label="Using an app"
          onClick={() => navigate(`/t/${t.id}`)}
          data-testid="thread-picture"
        >
          <LiveScreen src={frame?.url} />
        </button>
      )}
      {all.slice(0, MOST).map((p, i) => (
        <span key={p.key} className="bit" data-out={i >= shown || undefined} inert={i >= shown}>
          <FileChip icon={p.icon} name={p.name} onClick={p.open} testId="thread-made" />
        </span>
      ))}
      {all.length > shown && <span className="rest t-sub t2 num">{`+${all.length - shown}`}</span>}
    </div>
  );
}
