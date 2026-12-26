import type { ChangedFile } from "@app/protocol";
import { counts, splitPath } from "../../lib/git.ts";
import { DiffLines } from "./DiffLines.tsx";

export function FileDiff({
  file,
  name,
  open,
  onOpen,
  split,
  thread,
}: {
  file: ChangedFile;
  name: string;
  open: boolean;
  onOpen: (open: boolean) => void;
  split?: boolean;
  thread?: string;
}) {
  const { dir } = splitPath(file.path);
  return (
    <section className="card diff" data-path={file.path} data-testid="file">
      <button
        type="button"
        className="fh"
        title={file.path}
        aria-expanded={open}
        onClick={() => onOpen(!open)}
        data-testid="file-head"
      >
        <b className="one">{name}</b>
        <span className="t3 one grow">{dir}</span>
        <span className="t2 num">{counts(file)}</span>
      </button>
      {open && <DiffLines file={file} split={split} thread={thread} />}
    </section>
  );
}
