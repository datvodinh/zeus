import type { ArtifactVm } from "@app/client";
import { navigate } from "../../lib/router.ts";
import { ArtifactThumb } from "./Thumb.tsx";
import { artifactPath, cardLine } from "./words.ts";

/** An artifact as the Overview's row and See all draw it: its live preview, a dot for a version not opened here,
 * the title and "Doc · v3 · 15:18". The whole card opens it. */
export function ArtifactPreview({ a, unseen }: { a: ArtifactVm; unseen: boolean }) {
  return (
    <div className="acv" data-testid="artifact-preview">
      <ArtifactThumb a={a} />
      <span className="acm">
        {unseen && <i className="adot" data-testid="artifact-unseen" />}
        <b>{a.title}</b>
        <small>{cardLine(a)}</small>
      </span>
      <button
        type="button"
        className="acvopen"
        aria-label={unseen ? `Open ${a.title}, updated` : `Open ${a.title}`}
        onClick={() => navigate(artifactPath(a.project, a.name))}
        data-testid="artifact-open"
      />
    </div>
  );
}
