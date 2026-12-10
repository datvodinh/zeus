import { Icon } from "@app/ui";
import { type DragEvent, useRef, useState } from "react";
import { toast } from "../../lib/toast.ts";
import { addFiles } from "./AttachPlus.tsx";
import { type Uploads, uploads } from "./uploads.ts";

/** Add File (the Overview's plus on Files): the browser's file picker, then each file straight into uploads/. */
export function AddFile({ project, u = uploads }: { project: string; u?: Uploads }) {
  const input = useRef<HTMLInputElement>(null);
  return (
    <>
      <button
        type="button"
        className="gbtn glass"
        aria-label="Add File"
        onClick={() => input.current?.click()}
        data-testid="add-file"
      >
        <Icon name="plus" size="s" />
      </button>
      <input
        ref={input}
        type="file"
        multiple
        hidden
        onChange={(e) => {
          const files = [...(e.currentTarget.files ?? [])];
          e.currentTarget.value = "";
          for (const f of files) void u.put(project, f).catch((err: Error) => toast(err.message));
        }}
        data-testid="add-file-input"
      />
    </>
  );
}

const files = (e: DragEvent) => e.dataTransfer.types.includes("Files");

/** Dropping files on the chat puts them in the tray, as Upload File does. */
export function useDropFiles(project: string, u: Uploads = uploads) {
  const [over, setOver] = useState(false);
  return {
    over,
    onDragOver: (e: DragEvent) => {
      if (!files(e)) return;
      e.preventDefault();
      setOver(true);
    },
    onDragLeave: (e: DragEvent) => {
      if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setOver(false);
    },
    onDrop: (e: DragEvent) => {
      if (!files(e)) return;
      e.preventDefault();
      setOver(false);
      addFiles(project, e.dataTransfer.files, u);
    },
  };
}
