import type { FileRefVm } from "@app/client";
import { FileIcon, fileGlyph } from "@app/ui";
import { openFile } from "../../lib/fileOpen.ts";
import { base, size, thumbURL } from "./words.ts";

/** Files in a message you sent, above your bubble (Attach.swift, SentFiles): pictures as thumbnails, other files as
 * cards with their size. A tap opens the viewer. */
export function SentFiles({ project, files, dim }: { project: string; files: FileRefVm[]; dim?: boolean }) {
  if (!files.length) return null;
  const images = files.filter((f) => f.mime.startsWith("image/"));
  const others = files.filter((f) => !f.mime.startsWith("image/"));
  return (
    <div className={dim ? "sentfiles dim" : "sentfiles"}>
      {images.length > 0 && (
        <div className="row sentimgs">
          {images.map((f) => (
            <button
              type="button"
              key={f.path}
              onClick={() => openFile({ project, path: f.path })}
              aria-label={base(f.path)}
              data-testid="sent-image"
            >
              <FileIcon
                glyph="image"
                side={images.length === 1 ? 160 : 100}
                src={thumbURL(project, f.path)}
              />
            </button>
          ))}
        </div>
      )}
      {others.map((f) => (
        <button
          type="button"
          key={f.path}
          className="sentfile"
          onClick={() => openFile({ project, path: f.path })}
          data-testid="sent-file"
        >
          <FileIcon glyph={fileGlyph(f.path)} side={28} />
          <span className="col">
            <span className="sname">{base(f.path)}</span>
            <span className="ssize mono">{size(f.size)}</span>
          </span>
        </button>
      ))}
    </div>
  );
}

/** Files the coordinator or a thread points at under its words: a chip each that opens the viewer. */
export function FileChips({ project, files }: { project: string; files: FileRefVm[] }) {
  if (!files.length) return null;
  return (
    <div className="chips">
      {files.map((f) => (
        <button
          type="button"
          key={f.path}
          className="chip fchip opens"
          onClick={() => openFile({ project, path: f.path })}
          data-testid="file-chip"
        >
          {base(f.path)}
        </button>
      ))}
    </div>
  );
}
