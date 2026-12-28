import type { FileEntry } from "@app/protocol";
import { SwipeDelete } from "@app/ui";
import { Nothing } from "../../../components/chrome/Nothing.tsx";
import { FileRow } from "../../../components/files/FileRow.tsx";
import { iconOf } from "../../../components/files/kind.ts";
import { daysLeft } from "../../../components/files/order.ts";
import { removeFile, restoreFile } from "../../../components/files/removing.ts";
import { useLiveFiles } from "../../../components/files/useFiles.ts";
import { base, line, who } from "../../../components/files/words.ts";
import { useHold } from "../../../components/menu/useHold.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { useProjectName } from "../../../hooks/useProjectName.ts";
import { openFile } from "../../../lib/fileOpen.ts";
import { count } from "../../../lib/format.ts";
import { toast } from "../../../lib/toast.ts";

const restoreAction = {
  label: "Restore",
  icon: "history" as const,
  swipeTestId: "file-swipe-restore",
  buttonTestId: "file-restore",
};

const left = (e: FileEntry) => `${count(daysLeft(Number(e.deletedMs)), "day")} left`;

export function Trash({ project }: { project: string }) {
  const c = useClient();
  const list = useLiveFiles(project, { prefix: ".trash", recursive: true });
  const restore = async (e: FileEntry) => {
    if (!(await restoreFile(c, project, e.path))) return;
    toast(`${base(e.path)} is back`);
    list.reload();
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
          drop={() => removeFile(c, project, e)}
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
  const name = useProjectName(project);
  const hold = useHold(() => ({
    testId: "file-menu",
    items: [
      { label: "Restore", onSelect: restore, testId: "hold-restore" },
      { label: "Delete Now", danger: true, divider: true, onSelect: drop, testId: "hold-delete-now" },
    ],
  }));
  return (
    <SwipeDelete onDelete={restore} action={restoreAction}>
      <FileRow
        hold={hold}
        icon={iconOf(e.path, e.mime)}
        name={e.name}
        line={line([who(e.by, name), left(e)])}
        onClick={() => openFile({ project, path: e.path, entry: e })}
        testId="file-row"
        path={e.path}
      />
    </SwipeDelete>
  );
}
