import type { FileEntry } from "@app/protocol";
import { SwipeDelete } from "@app/ui";
import type { ReactNode } from "react";
import { FileRow } from "../../components/files/FileRow.tsx";
import { line, who } from "../../components/files/words.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { useClient } from "../../hooks/useClient.ts";
import { openFile } from "../../lib/fileOpen.ts";
import { toast } from "../../lib/toast.ts";
import { daysLeft } from "./order.ts";
import { listFiles, useLiveFiles } from "./useFiles.ts";

const restoreAction = {
  label: "Restore",
  icon: "history" as const,
  swipeTestId: "file-swipe-restore",
  buttonTestId: "file-restore",
};

/** Recently Deleted (FileScreens.swift, deleted): newest deleted first with the days left; Restore by swipe on a
 * phone or from the menu (right-click, hold), and Delete Now. */
export function Trash({ project }: { project: string }) {
  const c = useClient();
  const list = useLiveFiles(project, (c) => listFiles(c, project, { prefix: ".trash", recursive: true }), []);
  const restore = async (e: FileEntry) => {
    try {
      await c.call("fileRestore", { project, path: e.path }, "file");
      toast("Restored");
      list.reload();
    } catch (err) {
      toast((err as Error).message);
    }
  };
  const deleteNow = async (e: FileEntry) => {
    try {
      await c.request("fileDelete", { project, path: e.path });
      list.reload();
    } catch (err) {
      toast((err as Error).message);
    }
  };
  if (!list.data) return null;
  const entries = list.data.toSorted((a, b) => Number(b.deletedMs - a.deletedMs));
  if (!entries.length)
    return (
      <div className="fempty" data-testid="files-trash">
        Nothing deleted
      </div>
    );
  return (
    <div className="fgrp" data-testid="files-trash">
      {entries.map((e) => (
        <Deleted key={e.path} onRestore={() => void restore(e)} onDelete={() => void deleteNow(e)}>
          <FileRow
            project={project}
            entry={e}
            sub={line([who(e.by), `${daysLeft(Number(e.deletedMs))} days left`])}
            onClick={() => openFile({ project, path: e.path, entry: e })}
          />
        </Deleted>
      ))}
    </div>
  );
}

function Deleted({
  onRestore,
  onDelete,
  children,
}: {
  onRestore: () => void;
  onDelete: () => void;
  children: ReactNode;
}) {
  const hold = useHold(() => ({
    testId: "file-menu",
    items: [
      { label: "Restore", icon: "history", onSelect: onRestore, testId: "hold-restore" },
      { label: "Delete Now", icon: "trash", danger: true, onSelect: onDelete, testId: "hold-delete-now" },
    ],
  }));
  return (
    <div {...hold}>
      <SwipeDelete onDelete={onRestore} action={restoreAction}>
        {children}
      </SwipeDelete>
    </div>
  );
}
