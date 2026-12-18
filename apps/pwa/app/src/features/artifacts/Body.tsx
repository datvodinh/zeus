import type { ArtifactVm } from "@app/client";
import { useRef } from "react";
import { useBridge, usePage } from "../../components/artifacts/index.ts";

/** A version that could not be read, with the way to try again. */
export function Failed({ title, err, retry }: { title: string; err: string; retry?: () => void }) {
  return (
    <div className="fempty" data-testid="artifact-failed">
      <b>Couldn’t open {title}</b>
      <span>{err}</span>
      {retry && (
        <button type="button" className="mbtn" onClick={retry} data-testid="try-again">
          Try Again
        </button>
      )}
    </div>
  );
}

/** A page, on the content host in a sandbox with an origin of its own: no cookie, no storage of the app's and no
 * request to its server reach it, and the host's headers keep it off the internet. Its rows come through the
 * bridge, which the app answers with its own session; rowsMs is when they last changed. */
export function PageView({ a, rowsMs }: { a: ArtifactVm; rowsMs: number }) {
  const page = usePage(a.project, a.name, a.version);
  const frame = useRef<HTMLIFrameElement>(null);
  useBridge(frame, a.project, a.name, rowsMs, true);
  if (page.err) return <Failed title={a.title} err={page.err} retry={page.retry} />;
  if (!page.url) return null;
  return (
    <iframe
      ref={frame}
      className="aframe"
      src={page.url}
      title={a.title}
      sandbox="allow-scripts allow-forms"
      allow="clipboard-write"
      referrerPolicy="no-referrer"
      data-testid="artifact-frame"
    />
  );
}
