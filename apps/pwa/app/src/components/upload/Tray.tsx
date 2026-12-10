import { FileIcon, fileGlyph, Icon } from "@app/ui";
import { size, thumbURL } from "../files/words.ts";
import { type UpItem, type Uploads, uploads } from "./uploads.ts";

const testIds = { uploading: "tray-uploading", failed: "tray-failed", ready: "tray-item" } as const;

/** The composer's tray (Attach.swift, ComposerTray): what goes with the next message. An upload shows a ring until
 * done; a failed one a red × that retries; the corner × takes it out. */
export function Tray({ project, items, u = uploads }: { project: string; items: UpItem[]; u?: Uploads }) {
  if (!items.length) return null;
  return (
    <div className="tray" data-testid="composer-tray">
      {items.map((it) => (
        <div key={it.id} className="ttile" data-testid={testIds[it.state]} title={it.error || undefined}>
          {it.mime.startsWith("image/") ? (
            <FileIcon
              glyph="image"
              side={62}
              src={it.preview || (it.path ? thumbURL(project, it.path) : undefined)}
            />
          ) : (
            <span className="tfile">
              <FileIcon glyph={fileGlyph(it.name)} side={28} />
              <span className="col">
                <span className="tname">{it.name}</span>
                {it.size > 0 && <span className="tsize mono">{size(it.size)}</span>}
              </span>
            </span>
          )}
          {it.state === "uploading" && <Ring p={it.progress} />}
          {it.state === "failed" && (
            <button
              type="button"
              className="tfail"
              aria-label="Upload failed, tap to retry"
              onClick={() => u.retry(it.id)}
              data-testid="tray-retry"
            >
              <Icon name="x" size="xs" />
            </button>
          )}
          <button
            type="button"
            className="tremove"
            aria-label={`Remove ${it.name}`}
            onClick={() => u.remove(it.id)}
            data-testid="tray-remove"
          >
            <Icon name="x" size="xs" />
          </button>
        </div>
      ))}
    </div>
  );
}

function Ring({ p }: { p: number }) {
  const c = 2 * Math.PI * 11;
  return (
    <span className="tring" role="progressbar" aria-valuenow={Math.round(p * 100)} aria-label="Uploading">
      <svg viewBox="0 0 26 26" width="26" height="26" aria-hidden="true">
        <circle cx="13" cy="13" r="11" className="track" />
        <circle
          cx="13"
          cy="13"
          r="11"
          className="done"
          strokeDasharray={`${c * Math.max(0.05, p)} ${c}`}
          transform="rotate(-90 13 13)"
        />
      </svg>
    </span>
  );
}
