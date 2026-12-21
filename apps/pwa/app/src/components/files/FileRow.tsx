import type { FileEntry } from "@app/protocol";
import { FileIcon, fileGlyph, Icon } from "@app/ui";
import type { HoldProps } from "../menu/useHold.ts";
import { isDir, thumbURL } from "./words.ts";

/** One file or folder (Files.swift, FileRow): the icon, the name over its line, a count for folders, a chevron. */
export function FileRow({
  project,
  entry,
  title,
  sub,
  lock,
  count,
  highlight,
  testId,
  hold,
  onClick,
}: {
  project: string;
  entry: FileEntry;
  title?: string;
  sub?: string;
  lock?: boolean;
  count?: number;
  highlight?: boolean;
  testId?: string;
  /** The row's menu, by right-click or hold (`useHold`). */
  hold?: HoldProps;
  onClick: () => void;
}) {
  const dir = isDir(entry);
  const copy = !!entry.conflictOf;
  const image = !dir && entry.mime.startsWith("image/");
  return (
    <button
      {...hold}
      type="button"
      className={highlight ? "frow fresh" : "frow"}
      onClick={onClick}
      data-testid={testId ?? (dir ? "file-folder" : copy ? "file-conflict" : "file-row")}
      data-path={entry.path}
    >
      <FileIcon
        glyph={dir ? (entry.path === ".trash" ? "trash" : "folder") : fileGlyph(entry.name)}
        src={image ? thumbURL(project, entry.path) : undefined}
      />
      <span className="ftext">
        <span className="fname">{title ?? entry.name}</span>
        {sub && (
          <span className="fsub">
            {lock && <Icon name="lock" size="xs" />}
            {copy && <Icon name="copy" size="xs" />}
            <span>{sub}</span>
          </span>
        )}
      </span>
      {count !== undefined && <span className="fcount">{count}</span>}
      <Icon name="chevR" size="s" className="fchev" />
    </button>
  );
}
