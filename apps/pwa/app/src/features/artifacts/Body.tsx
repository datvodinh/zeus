import type { ArtifactVm } from "@app/client";
import { Button } from "@app/ui";
import { useRef } from "react";
import { useBridge, usePage } from "../../components/artifacts/index.ts";
import { Nothing } from "../../components/chrome/Nothing.tsx";

export function Failed({ title, err, retry }: { title: string; err: string; retry?: () => void }) {
  return (
    <Nothing words={`Couldn’t open ${title}`} mood="error" size={128} testId="artifact-failed">
      <p className="t-sub t2">{err}</p>
      {retry && (
        <Button onClick={retry} testId="try-again">
          Try Again
        </Button>
      )}
    </Nothing>
  );
}

export function PageView({ a, rowsMs }: { a: ArtifactVm; rowsMs: number }) {
  const page = usePage(a.project, a.name, a.version);
  const frame = useRef<HTMLIFrameElement>(null);
  useBridge(frame, a.project, a.name, rowsMs, true);
  if (page.err) return <Failed title={a.title} err={page.err} retry={page.retry} />;
  if (!page.url) return null;
  return (
    <iframe
      ref={frame}
      src={page.url}
      title={a.title}
      sandbox="allow-scripts allow-forms"
      allow="clipboard-write"
      referrerPolicy="no-referrer"
      data-testid="artifact-frame"
    />
  );
}
