import type { FileEntry } from "@app/protocol";
import { SwipeDelete } from "@app/ui";
import { Nothing } from "../../../components/chrome/Nothing.tsx";
import { PlainRow } from "../../../components/files/FileCard.tsx";
import { base, line, who } from "../../../components/files/words.ts";
import { useHold } from "../../../components/menu/useHold.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { openFile } from "../../../lib/fileOpen.ts";
import { toast } from "../../../lib/toast.ts";
import { restoreFile } from "../removing.ts";
import { listFiles, useLiveFiles } from "../useFiles.ts";
import { daysLeft } from "./order.ts";

const restoreAction = {
  label: "Restore",
  icon: "history" as const,
  swipeTestId: "file-swipe-restore",
  buttonTestId: "file-restore",
};

const left = (e: FileEntry) => {
  const n = daysLeft(Number(e.deletedMs));
  return n === 1 ? "1 day left" : `${n} days left`;
};

export function Trash({ project }: { project: string }) {
  const c = useClient();
  const list = useLiveFiles(project, (x) => listFiles(x, project, { prefix: ".trash", recursive: true }), []);
  const restore = async (e: FileEntry) => {
    if (!(await restoreFile(c, project, e.path))) return;
    toast(`${base(e.path)} is back`);
    list.reload();
  };
  const drop = async (e: FileEntry) => {
    try {
      await c.request("fileDelete", { project, path: e.path });
      list.reload();
    } catch (err) {
      toast((err as Error).message);
    }
  };
  if (!list.data) return null;
  const entries = list.data.toSorted((a, b) => Number(b.deletedMs - a.deletedMs));
  if (!entries.length) return <Nothing words="Nothing was deleted" size={128} testId="files-trash" />;
  return (
    <div className="bare" data-testid="files-trash">
      {entries.map((e) => (
        <Deleted
          key={e.path}
          project={project}
          e={e}
          restore={() => void restore(e)}
          drop={() => void drop(e)}
        />
      ))}
    </div>
  );
}

function Deleted({
  project,
  e,
  restore,
  drop,
}: {
  project: string;
  e: FileEntry;
  restore: () => void;
  drop: () => void;
}) {
  const hold = useHold(() => ({
    testId: "file-menu",
    items: [
      { label: "Restore", onSelect: restore, testId: "hold-restore" },
      { label: "Delete Now", danger: true, divider: true, onSelect: drop, testId: "hold-delete-now" },
    ],
  }));
  return (
    <SwipeDelete onDelete={restore} action={restoreAction}>
      <PlainRow
        hold={hold}
        name={e.name}
        line={line([who(e.by), left(e)])}
        onClick={() => openFile({ project, path: e.path, entry: e })}
        testId="file-row"
        path={e.path}
      />
    </SwipeDelete>
  );
}
