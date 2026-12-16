import type { ArtifactVm } from "@app/client";
import { usePage } from "../../components/artifacts/index.ts";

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
 * request to its server reach it, and the host's headers keep it off the internet. */
export function PageView({ a }: { a: ArtifactVm }) {
  const page = usePage(a.project, a.name, a.version);
  if (page.err) return <Failed title={a.title} err={page.err} retry={page.retry} />;
  if (!page.url) return null;
  return (
    <iframe
      className="aframe"
      src={page.url}
      title={a.title}
      sandbox="allow-scripts"
      referrerPolicy="no-referrer"
      data-testid="artifact-frame"
    />
  );
}
