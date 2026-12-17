import type { ArtifactVm } from "@app/client";
import { Sheet } from "@app/ui";
import { useState } from "react";
import { fileURL, kindWord, useText } from "../../components/artifacts/index.ts";
import { useClient } from "../../hooks/useClient.ts";

/** Whether you edit an artifact's file in the app: every kind but media, whose file names pictures and videos. */
export const editable = (kind: string) => kind !== "media";

/** Your edit of an artifact's file: its whole text, and Save, which makes the next version over the one open. A
 * version that came in meanwhile refuses it, and says so. */
export function EditSheet({
  a,
  onSaved,
  onClose,
}: {
  a: ArtifactVm;
  onSaved: () => void;
  onClose: () => void;
}) {
  const c = useClient();
  const file = useText(fileURL(a.project, a.name, a.version));
  const [draft, setDraft] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const text = draft ?? file.text ?? "";
  const save = async () => {
    if (busy || draft === null || draft === file.text) return;
    setBusy(true);
    setErr("");
    try {
      await c.call(
        "artifactEdit",
        { project: a.project, name: a.name, base: a.version, text: draft },
        "artifactEdited",
      );
      onSaved();
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Sheet title={`Edit ${kindWord(a.kind)}`} onClose={onClose}>
      <div className="aedit" data-testid="artifact-edit">
        <small className="aeditfile mono">{a.entry}</small>
        {file.err ? (
          <span className="aediterr">{file.err}</span>
        ) : (
          <textarea
            className="aedittext mono"
            value={text}
            disabled={file.text === null || busy}
            spellCheck={a.kind === "doc"}
            aria-label={`${a.entry} of ${a.title}`}
            onChange={(e) => setDraft(e.target.value)}
            data-testid="artifact-edit-text"
          />
        )}
        {err && (
          <span className="aediterr" role="alert" data-testid="artifact-edit-error">
            {err}
          </span>
        )}
        <div className="aeditbar">
          <button type="button" className="mbtn" onClick={onClose}>
            Cancel
          </button>
          <button
            type="button"
            className="mbtn pri"
            disabled={busy || draft === null || draft === file.text}
            onClick={() => void save()}
            data-testid="artifact-edit-save"
          >
            Save as v{a.version + 1}
          </button>
        </div>
      </div>
    </Sheet>
  );
}
