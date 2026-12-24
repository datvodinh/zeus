import { type DragEvent, useRef, useState } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { toast } from "../../lib/toast.ts";
import { NavButton } from "../chrome/NavButton.tsx";
import { addFiles } from "./AttachPlus.tsx";
import { type Uploads, uploads } from "./uploads.ts";

export function AddFile({ project, dir = "", u = uploads }: { project: string; dir?: string; u?: Uploads }) {
  const c = useClient();
  const input = useRef<HTMLInputElement>(null);
  const put = async (f: File) => {
    try {
      const { path } = await u.put(project, f);
      if (dir && dir !== "uploads")
        await c.call(
          "fileMove",
          { project, from: path, to: `${dir}/${path.split("/").at(-1) ?? f.name}` },
          "file",
        );
    } catch (e) {
      toast((e as Error).message);
    }
  };
  return (
    <>
      <NavButton icon="plus" label="Add a File" onClick={() => input.current?.click()} testId="add-file" />
      <input
        ref={input}
        type="file"
        multiple
        hidden
        onChange={(e) => {
          const files = [...(e.currentTarget.files ?? [])];
          e.currentTarget.value = "";
          for (const f of files) void put(f);
        }}
        data-testid="add-file-input"
      />
    </>
  );
}

const files = (e: DragEvent) => e.dataTransfer.types.includes("Files");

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
