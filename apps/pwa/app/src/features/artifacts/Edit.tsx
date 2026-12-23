import type { ArtifactVm } from "@app/client";
import { Button, Sheet } from "@app/ui";
import { useState } from "react";
import { fileURL, useText } from "../../components/artifacts/index.ts";
import { useClient } from "../../hooks/useClient.ts";

export const editable = (kind: string) => kind !== "media";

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
  const changed = draft !== null && draft !== file.text;
  const save = async () => {
    if (busy || !changed) return;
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
  const wrong = file.err || err;
  return (
    <Sheet
      title={`Edit ${a.title}`}
      onClose={onClose}
      tall
      width={760}
      testId="artifact-edit"
      foot={
        <Button main wide disabled={busy || !changed} onClick={() => void save()} testId="artifact-edit-save">
          Save as v{a.version + 1}
        </Button>
      }
    >
      <textarea
        className="field mono whole"
        value={draft ?? file.text ?? ""}
        disabled={file.text === null || busy}
        spellCheck={a.kind === "doc"}
        aria-label={`${a.entry} of ${a.title}`}
        onChange={(e) => setDraft(e.target.value)}
        data-testid="artifact-edit-text"
      />
      {wrong && (
        <p className="red" role="alert" data-testid="artifact-edit-error">
          {wrong}
        </p>
      )}
    </Sheet>
  );
}
