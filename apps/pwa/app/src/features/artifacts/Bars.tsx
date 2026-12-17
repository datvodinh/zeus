import type { ArtifactVm } from "@app/client";
import { Icon } from "@app/ui";
import type { ReactNode } from "react";
import { kindIcon } from "../../components/artifacts/index.ts";
import { Back } from "../../components/chrome/Back.tsx";

const parts: Record<string, string> = {
  deck: "a slide",
  table: "a row",
  diagram: "a box",
  media: "an item",
  doc: "a section",
  chart: "the chart",
};

/** What comment mode asks for: "Tap a slide to comment", "Click a row to comment". */
export const pickHint = (kind: string, wide: boolean) =>
  `${wide ? "Click" : "Tap"} ${parts[kind] ?? "the page"} to comment`;

/** The bar on top: back, the title with the version (the version menu on the Mac's sizes), Edit, Comment and Fill. */
export function TopBar({
  a,
  back,
  wide,
  full,
  commenting,
  menu,
  onVersions,
  onEdit,
  onComment,
  onFill,
}: {
  a: ArtifactVm;
  back: string;
  wide: boolean;
  full: boolean;
  commenting: boolean;
  menu: ReactNode;
  onVersions: () => void;
  onEdit?: () => void;
  onComment: () => void;
  onFill: () => void;
}) {
  const cap = (
    <>
      <span className="atile2">
        <Icon name={kindIcon(a.kind)} size="xs" />
      </span>
      <b data-testid="title">{a.title}</b>
      <small data-testid="artifact-version">v{a.version}</small>
    </>
  );
  return (
    <div className="thbar">
      {!full && <Back to={back} />}
      {wide ? (
        <span className="kcapw">
          <button
            type="button"
            className="tcap glass acap"
            aria-haspopup="dialog"
            aria-label={`${a.title}, v${a.version}, versions`}
            onClick={onVersions}
            data-testid="artifact-cap"
          >
            {cap}
            <Icon name="chevD" size="xs" />
          </button>
          {menu}
        </span>
      ) : (
        <span className="tcap glass acap">{cap}</span>
      )}
      {wide && (
        <>
          {onEdit && (
            <button
              type="button"
              className="gbtn glass"
              aria-label="Edit"
              onClick={onEdit}
              data-testid="artifact-edit-open"
            >
              <Icon name="pencil" size="s" />
            </button>
          )}
          <button
            type="button"
            className={commenting ? "gbtn prom" : "gbtn glass"}
            aria-label="Comment"
            aria-pressed={commenting}
            onClick={onComment}
            data-testid="artifact-comment"
          >
            <Icon name="chat" size="s" />
          </button>
          <button
            type="button"
            className="gbtn glass"
            aria-label={full ? "Back to the pane" : "Fill the window"}
            onClick={onFill}
            data-testid="artifact-fill"
          >
            <Icon name={full ? "shrink" : "expand"} size="s" />
          </button>
        </>
      )}
    </div>
  );
}

/** Comment mode's line at the foot: what to pick, and Cancel. */
export function PickBar({ kind, wide, onCancel }: { kind: string; wide: boolean; onCancel: () => void }) {
  return (
    <div className={wide ? "kpick" : "kfoot kpick glass"} data-testid="artifact-picking">
      <span>{pickHint(kind, wide)}</span>
      <button type="button" onClick={onCancel} data-testid="artifact-pick-cancel">
        Cancel
      </button>
    </div>
  );
}

/** The iPhone's bar at the foot: Comment, with how many there are, Edit, and the version, which opens the list. */
export function BottomBar({
  a,
  count,
  onComment,
  onEdit,
  onVersions,
}: {
  a: ArtifactVm;
  count: number;
  onComment: () => void;
  onEdit?: () => void;
  onVersions: () => void;
}) {
  return (
    <div className="kfoot glass" data-testid="artifact-bar">
      <button type="button" onClick={onComment} data-testid="artifact-comment">
        <span className="kib">
          <Icon name="chat" size="s" />
          {count > 0 && <i className="kn">{count}</i>}
        </span>
        <span>Comment</span>
      </button>
      {onEdit && (
        <button type="button" onClick={onEdit} data-testid="artifact-edit-open">
          <Icon name="pencil" size="s" />
          <span>Edit</span>
        </button>
      )}
      <button type="button" onClick={onVersions} aria-label="Versions" data-testid="artifact-versions-open">
        <Icon name="history" size="s" />
        <span className="mono">v{a.version}</span>
      </button>
    </div>
  );
}
