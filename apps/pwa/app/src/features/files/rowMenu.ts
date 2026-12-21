import type { Client } from "@app/client";
import type { FileEntry } from "@app/protocol";
import { isDir, rawURL, readOnly } from "../../components/files/words.ts";
import type { MenuContent } from "../../components/menu/menu.ts";
import { toast } from "../../lib/toast.ts";

/** A file row's menu, by right-click or hold (design system 06): Open, Download, and Delete with its Undo, as the
 * viewer offers them. A folder only opens; a read-only file is never deleted, and a project in git keeps no trash
 * to undo from. */
export function fileRowMenu(
  c: Client,
  project: string,
  e: FileEntry,
  open: () => void,
  inGit: boolean,
): MenuContent {
  const first = { label: "Open", icon: "chevR" as const, onSelect: open, testId: "hold-open-file" };
  if (isDir(e)) return { testId: "file-menu", items: [first] };
  const remove = () =>
    void c
      .request("fileDelete", { project, path: e.path })
      .then(() => {
        if (inGit) return toast("Deleted");
        toast("Deleted", "Undo", () => {
          void c.request("fileRestore", { project, path: e.path }).catch((x: Error) => toast(x.message));
        });
      })
      .catch((x: Error) => toast(x.message));
  const download = () => {
    const a = document.createElement("a");
    a.href = rawURL(project, e.path);
    a.download = e.name;
    a.click();
  };
  return {
    testId: "file-menu",
    items: [
      first,
      { label: "Download", icon: "download", onSelect: download, testId: "hold-download-file" },
      ...(readOnly(e)
        ? []
        : [
            {
              label: "Delete",
              icon: "trash" as const,
              danger: true,
              divider: true,
              onSelect: remove,
              testId: "hold-delete-file",
            },
          ]),
    ],
  };
}
