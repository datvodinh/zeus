import { stepped } from "@app/client";
import type { EditorSession } from "@app/protocol";
import { useEffect } from "react";
import { useLoad } from "../../hooks/useClient.ts";

/**
 * VS Code running on one of your workers, in the page. The editor comes from its own origin, apart from the app's:
 * what runs in it cannot reach your session here. The frame may not move this page away, and its address (the key
 * to the editor) is sent to no other site. Give it a `key` per worker so one editor never shows as another's.
 */
export function EditorFrame({
  machine,
  project,
  thread,
  threads,
  onSession,
}: {
  machine: string;
  project?: string;
  thread?: string;
  /** The agents' trees to open, by thread; the worker opens them as one workspace. */
  threads?: string[];
  onSession?: (s: EditorSession | undefined) => void;
}) {
  const asked = threads ?? [];
  const session = useLoad(
    // An editor is a terminal on the worker, so the broker opens one only after your passkey.
    (c) =>
      stepped(() =>
        c.call(
          "editorOpen",
          { machine, project: project ?? "", thread: thread ?? "", threads: asked },
          "editorSession",
        ),
      ),
    [machine, project, thread, asked.join(",")],
  );
  useEffect(() => onSession?.(session.data), [session.data, onSession]);
  if (session.error)
    return (
      <div className="edframe-note" data-testid="editor-error">
        <span>{session.error}</span>
        <button type="button" className="mbtn" onClick={session.reload}>
          Try Again
        </button>
      </div>
    );
  if (!session.data)
    return (
      <div className="edframe-note l2" data-testid="editor-starting">
        Starting the editor…
      </div>
    );
  return (
    <iframe
      className="edframe"
      title="Editor"
      src={session.data.url}
      // Its own origin keeps its storage and its sockets; it gets no way to navigate the app's page.
      // oxlint-disable-next-line react/iframe-missing-sandbox -- the editor is another origin than the app: with both flags it has its own origin's storage, never the app's
      sandbox="allow-scripts allow-same-origin allow-forms allow-popups allow-downloads allow-modals"
      allow="clipboard-read; clipboard-write"
      referrerPolicy="no-referrer"
      data-testid="editor-frame"
    />
  );
}
