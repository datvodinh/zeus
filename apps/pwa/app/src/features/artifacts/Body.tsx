import type { ArtifactVm } from "@app/client";
import { fileURL, pictures, usePage, useText } from "../../components/artifacts/index.ts";
import { markdown } from "../../feed/Markdown.tsx";

function Failed({ title, err, retry }: { title: string; err: string; retry: () => void }) {
  return (
    <div className="fempty" data-testid="artifact-failed">
      <b>Couldn’t open {title}</b>
      <span>{err}</span>
      <button type="button" className="mbtn" onClick={retry} data-testid="try-again">
        Try Again
      </button>
    </div>
  );
}

/** A doc, drawn by the app as Markdown: nothing in it runs, and its pictures come only from its own files. */
export function DocView({ a }: { a: ArtifactVm }) {
  const doc = useText(fileURL(a.project, a.name, a.version));
  if (doc.err) return <Failed title={a.title} err={doc.err} retry={doc.retry} />;
  if (doc.text === null) return null;
  return (
    <div className="adocv" data-testid="artifact-doc">
      {markdown(doc.text, undefined, pictures(a))}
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
