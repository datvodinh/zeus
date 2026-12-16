import type { ArtifactVm } from "@app/client";
import { Icon } from "@app/ui";
import { useRef, useState } from "react";
import { useWideWindow } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";
import { ArtifactPreview } from "./Preview.tsx";
import { useUnseen } from "./seen.ts";

const foldKey = "artifacts-row-folded";

function keptFolded(): boolean {
  try {
    return localStorage.getItem(foldKey) === "1";
  } catch {
    return false;
  }
}

function useFolded(): [boolean, (v: boolean) => void] {
  const [folded, setFolded] = useState(keptFolded);
  return [
    folded,
    (v) => {
      setFolded(v);
      try {
        if (v) localStorage.setItem(foldKey, "1");
        else localStorage.removeItem(foldKey);
      } catch {
        // Folding still works for this visit.
      }
    },
  ];
}

/** "Artifacts · N" at the head of the Overview's Threads, newest first: a heading that folds the row, See all, and
 * in a wide window the arrows that page through it. */
export function ArtifactsRow({ project, artifacts }: { project: string; artifacts: ArtifactVm[] }) {
  const [folded, setFolded] = useFolded();
  const wide = useWideWindow();
  const unseen = useUnseen();
  const car = useRef<HTMLDivElement>(null);
  if (!artifacts.length) return null;
  const page = (dir: 1 | -1) => {
    const el = car.current;
    el?.scrollBy({ left: dir * Math.max(200, el.clientWidth - 60), behavior: "smooth" });
  };
  return (
    <section className="arow" aria-label="Artifacts" data-testid="artifacts-row">
      <div className="arhead">
        <button
          type="button"
          className="arfold"
          aria-expanded={!folded}
          onClick={() => setFolded(!folded)}
          data-testid="artifacts-fold"
        >
          Artifacts<span> · {artifacts.length}</span>
          <Icon name="chevD" size="xs" />
        </button>
        <span className="sp" />
        <button
          type="button"
          className="arall"
          onClick={() => navigate(`/p/${encodeURIComponent(project)}/artifacts`)}
          data-testid="artifacts-all"
        >
          See all
        </button>
        {wide && !folded && (
          <>
            <button type="button" className="arpage" aria-label="Previous" onClick={() => page(-1)}>
              <Icon name="chevL" size="xs" />
            </button>
            <button type="button" className="arpage" aria-label="Next" onClick={() => page(1)}>
              <Icon name="chevR" size="xs" />
            </button>
          </>
        )}
      </div>
      {!folded && (
        <div className="arcar" ref={car} data-testid="artifacts-carousel">
          {artifacts.map((a) => (
            <ArtifactPreview key={a.name} a={a} unseen={unseen(a)} />
          ))}
        </div>
      )}
    </section>
  );
}
