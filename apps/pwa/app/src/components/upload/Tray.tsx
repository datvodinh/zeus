import { cx, Icon, KindIcon } from "@app/ui";
import { Cut } from "../files/Cut.tsx";
import { iconOf, kindOf } from "../files/kind.ts";
import { size, thumbURL } from "../files/words.ts";
import { type UpItem, type Uploads, uploads } from "./uploads.ts";

const testIds = { uploading: "tray-uploading", failed: "tray-failed", ready: "tray-item" } as const;

export function Tray({ project, items, u = uploads }: { project: string; items: UpItem[]; u?: Uploads }) {
  if (!items.length) return null;
  return (
    <div className="tray" data-testid="composer-tray">
      {items.map((it) => (
        <Held key={it.id} project={project} it={it} u={u} />
      ))}
    </div>
  );
}

function Held({ project, it, u }: { project: string; it: UpItem; u: Uploads }) {
  const src =
    it.preview || (it.path && kindOf(it.name, it.mime) === "picture" ? thumbURL(project, it.path) : "");
  return (
    <div
      className={cx("held-file", it.state, !src && "named")}
      data-testid={testIds[it.state]}
      title={it.error || it.name}
    >
      <span className="pv">
        {src ? (
          <img src={src} alt="" draggable={false} />
        ) : (
          <>
            <KindIcon name={iconOf(it.name, it.mime)} className="front" />
            <span className="tt">
              <Cut words={it.name} />
              <span className="ts num">{size(it.size)}</span>
            </span>
          </>
        )}
      </span>
      {it.state === "uploading" && <Ring p={it.progress} />}
      {it.state === "failed" && (
        <button
          type="button"
          className="again"
          aria-label="Upload failed, try again"
          onClick={() => u.retry(it.id)}
          data-testid="tray-retry"
        >
          <Icon name="refresh" size={18} weight={2.4} />
        </button>
      )}
      <button
        type="button"
        className="away"
        aria-label={`Remove ${it.name}`}
        onClick={() => u.remove(it.id)}
        data-testid="tray-remove"
      >
        <Icon name="x" size={11} weight={3} />
      </button>
    </div>
  );
}

function Ring({ p }: { p: number }) {
  const c = 2 * Math.PI * 11;
  return (
    <span className="ring" role="progressbar" aria-valuenow={Math.round(p * 100)} aria-label="Uploading">
      <svg viewBox="0 0 26 26" width="26" height="26" aria-hidden="true">
        <circle cx="13" cy="13" r="11" />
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
