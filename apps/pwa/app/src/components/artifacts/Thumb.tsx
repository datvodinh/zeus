import type { ArtifactVm } from "@app/client";
import { type CSSProperties, useLayoutEffect, useRef, useState } from "react";
import { markdown } from "../../feed/Markdown.tsx";
import { useBridge } from "./bridge.ts";
import { KindPreview, typedKind } from "./kinds/index.ts";
import { usePage } from "./load.ts";
import { pictures } from "./words.ts";

// Drawn at a phone's width, then shrunk to the paper: a preview shows the layout a phone shows.
const drawn = 360;

function useFit() {
  const ref = useRef<HTMLSpanElement>(null);
  const [k, setK] = useState(0.6);
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    const fit = () => {
      if (el.clientWidth) setK(el.clientWidth / drawn);
    };
    fit();
    if (typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(fit);
    ro.observe(el);
    return () => ro.disconnect();
  }, []);
  return { ref, k };
}

function PagePreview({ a }: { a: ArtifactVm }) {
  const page = usePage(a.project, a.name, a.version);
  const frame = useRef<HTMLIFrameElement>(null);
  useBridge(frame, a.project, a.name, a.rowsMs, false);
  if (!page.url) return null;
  return (
    <iframe
      ref={frame}
      className="athumbpage"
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

/** A live preview of an artifact's latest version: a doc's first lines, its page running in the sandbox, or the start
 * of a typed kind. Nothing in it takes a click or the keyboard: the card around it opens the artifact. */
export function ArtifactThumb({ a }: { a: ArtifactVm }) {
  const { ref, k } = useFit();
  return (
    <span className="athumb" aria-hidden inert data-testid="artifact-thumb">
      <span className="apaper" ref={ref}>
        <span className="ascale" style={{ "--k": k } as CSSProperties}>
          {a.kind === "html" ? (
            <PagePreview a={a} />
          ) : typedKind(a.kind) ? (
            <KindPreview v={a} />
          ) : (
            <span className="adoc">{markdown(a.excerpt, undefined, pictures(a))}</span>
          )}
        </span>
      </span>
    </span>
  );
}
