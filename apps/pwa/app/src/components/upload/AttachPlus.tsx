import { Icon } from "@app/ui";
import { useRef, useState } from "react";
import { toast } from "../../lib/toast.ts";
import { openMenu } from "../menu/menu.ts";
import { PickSheet } from "./PickSheet.tsx";
import { type Uploads, uploads } from "./uploads.ts";

/** Adds files to the tray, telling any the broker cannot take. */
export function addFiles(project: string, files: Iterable<File>, u: Uploads = uploads) {
  for (const f of files) {
    const why = u.upload(project, f);
    if (why) toast(why);
  }
}

/** The composer's plus (Composer.swift, plus): a menu with Upload File and Project Files. */
export function AttachPlus({ project, u = uploads }: { project: string; u?: Uploads }) {
  const input = useRef<HTMLInputElement>(null);
  const [picking, setPicking] = useState(false);
  return (
    <>
      <button
        type="button"
        className="cplus"
        aria-label="Add"
        onClick={(e) => {
          const r = e.currentTarget.getBoundingClientRect();
          openMenu({
            x: r.left,
            y: r.top,
            anchor: r,
            touch: false,
            testId: "attach-menu",
            items: [
              {
                label: "Upload File",
                icon: "up",
                onSelect: () => input.current?.click(),
                testId: "attach-upload",
              },
              {
                label: "Project Files",
                icon: "folder",
                onSelect: () => setPicking(true),
                testId: "attach-project-files",
              },
            ],
          });
        }}
        data-testid="composer-plus"
      >
        <Icon name="plus" size="s" />
      </button>
      <input
        ref={input}
        type="file"
        multiple
        hidden
        onChange={(e) => {
          addFiles(project, e.currentTarget.files ?? [], u);
          e.currentTarget.value = "";
        }}
        data-testid="attach-input"
      />
      {picking && (
        <PickSheet
          project={project}
          onClose={() => setPicking(false)}
          onPick={(f) => {
            u.reference(project, f.path, Number(f.size), f.mime);
            setPicking(false);
          }}
        />
      )}
    </>
  );
}
