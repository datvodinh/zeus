import type { FileRefVm } from "@app/client";
import { cx } from "@app/ui";
import { openFile } from "../../lib/fileOpen.ts";
import { FileArt } from "./FileArt.tsx";
import { FileCard } from "./FileCard.tsx";
import { kindOf } from "./kind.ts";
import { base, thumbURL } from "./words.ts";

export function SentFiles({
  project,
  files,
  dim,
}: {
  project: string;
  files: (FileRefVm & { preview?: string })[];
  dim?: boolean;
}) {
  if (!files.length) return null;
  const pictures = files.filter((f) => kindOf(f.path, f.mime) === "picture");
  const others = files.filter((f) => !pictures.includes(f));
  return (
    <div className={cx("sent", dim && "wait")}>
      {pictures.map((f, i) => (
        <button
          type="button"
          key={i}
          className={cx("photo press", pictures.length === 1 && "alone")}
          onClick={() => openFile({ project, path: f.path })}
          aria-label={base(f.path)}
          disabled={dim}
          data-testid="sent-image"
        >
          <img src={f.preview || thumbURL(project, f.path)} alt="" loading="lazy" draggable={false} />
        </button>
      ))}
      {others.map((f) => (
        <FileCard
          key={f.path}
          name={base(f.path)}
          art={<FileArt project={project} file={f} />}
          onClick={() => openFile({ project, path: f.path })}
          testId="sent-file"
        />
      ))}
    </div>
  );
}

export function FileCards({ project, files }: { project: string; files: FileRefVm[] }) {
  return files.map((f) => (
    <FileCard
      key={f.path}
      name={base(f.path)}
      art={<FileArt project={project} file={f} />}
      onClick={() => openFile({ project, path: f.path })}
      testId="file-chip"
    />
  ));
}
