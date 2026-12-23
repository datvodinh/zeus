import { Icon } from "@app/ui";
import { useRef, useState } from "react";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { toast } from "../../lib/toast.ts";
import { type MenuItem, openMenu, toggles } from "../menu/menu.ts";
import { PickSheet } from "./PickSheet.tsx";
import { type Uploads, uploads } from "./uploads.ts";

export function addFiles(project: string, files: Iterable<File>, u: Uploads = uploads) {
  for (const f of files) {
    const why = u.upload(project, f);
    if (why) toast(why);
  }
}

export function AttachPlus({
  project,
  more,
  u = uploads,
}: {
  project: string;
  more?: MenuItem[];
  u?: Uploads;
}) {
  const wide = useWideWindow();
  const input = useRef<HTMLInputElement>(null);
  const [picking, setPicking] = useState(false);
  return (
    <>
      <button
        type="button"
        className="round press"
        aria-label="Attach"
        onClick={(e) => {
          const from = e.currentTarget;
          if (!toggles(from)) return;
          openMenu({
            from,
            testId: "attach-menu",
            items: [
              { label: "Upload a File", onSelect: () => input.current?.click(), testId: "attach-upload" },
              { label: "Project Files", onSelect: () => setPicking(true), testId: "attach-project-files" },
              ...(more ?? []),
            ],
          });
        }}
        data-testid="composer-plus"
      >
        <Icon name="plus" size={wide ? 17 : 21} weight={2.2} />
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
