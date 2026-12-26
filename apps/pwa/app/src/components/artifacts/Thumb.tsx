import type { ArtifactVm } from "@app/client";
import { useRef } from "react";
import { markdown } from "../../feed/Markdown.tsx";
import { Paper } from "../files/Paper.tsx";
import { useBridge } from "./bridge.ts";
import { KindPreview, typedKind } from "./kinds/index.ts";
import { usePage } from "./load.ts";
import { pictures } from "./words.ts";

function PagePreview({ a }: { a: ArtifactVm }) {
  const page = usePage(a.project, a.name, a.version);
  const frame = useRef<HTMLIFrameElement>(null);
  useBridge(frame, a.project, a.name, a.rowsMs, false);
  if (!page.url) return null;
  return (
    <iframe
      ref={frame}
      className="live"
      src={page.url}
      title={a.title}
      sandbox="allow-scripts"
      referrerPolicy="no-referrer"
      loading="lazy"
      tabIndex={-1}
      data-testid="artifact-thumb-page"
    />
  );
}

export function ArtifactThumb({ a }: { a: ArtifactVm }) {
  return (
    <Paper testId="artifact-thumb">
      {a.kind === "html" ? (
        <PagePreview a={a} />
      ) : typedKind(a.kind) ? (
        <KindPreview v={a} />
      ) : (
        <span className="doc">{markdown(a.excerpt, undefined, pictures(a))}</span>
      )}
    </Paper>
  );
}
