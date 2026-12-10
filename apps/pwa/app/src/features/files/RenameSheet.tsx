import { Sheet } from "@app/ui";
import { useState } from "react";

/** Rename (FileViewer.swift's alert): the name, Cancel and Rename; an unchanged or empty name does nothing. */
export function RenameSheet({
  name,
  onRename,
  onClose,
}: {
  name: string;
  onRename: (name: string) => void;
  onClose: () => void;
}) {
  const [v, setV] = useState(name);
  const n = v.trim();
  return (
    <Sheet title="Rename" onClose={onClose} detent="partial">
      <form
        className="col rsheet"
        onSubmit={(e) => {
          e.preventDefault();
          if (n && n !== name) onRename(n);
          else onClose();
        }}
      >
        <input
          className="finput"
          aria-label="Name"
          value={v}
          onChange={(e) => setV(e.target.value)}
          autoFocus
          data-testid="file-rename-field"
        />
        <button type="submit" className="mbtn pri lg" disabled={!n} data-testid="file-rename-save">
          Rename
        </button>
        <button type="button" className="mbtn lg" onClick={onClose}>
          Cancel
        </button>
      </form>
    </Sheet>
  );
}
