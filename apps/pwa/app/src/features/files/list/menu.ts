import type { Client } from "@app/client";
import type { FileEntry } from "@app/protocol";
import { removeFile } from "../../../components/files/removing.ts";
import { download, isDir, readOnly } from "../../../components/files/words.ts";
import type { MenuContent } from "../../../components/menu/menu.ts";

export function fileMenu(c: Client, project: string, e: FileEntry, open: () => void): MenuContent {
  const first = { label: "Open", onSelect: open, testId: "hold-open-file" };
  if (isDir(e)) return { testId: "file-menu", items: [first] };
  return {
    testId: "file-menu",
    items: [
      first,
      { label: "Download", onSelect: () => download(project, e.path), testId: "hold-download-file" },
      ...(readOnly(e)
        ? []
        : [
            {
              label: "Delete",
              danger: true,
              divider: true,
              onSelect: () => removeFile(c, project, e),
              testId: "hold-delete-file",
            },
          ]),
    ],
  };
}
