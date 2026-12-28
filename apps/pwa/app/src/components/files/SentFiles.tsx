import type { FileRefVm } from "@app/client";
import { cx } from "@app/ui";
import { openFile } from "../../lib/fileOpen.ts";
import { FileBox } from "./FileBox.tsx";
import { iconOf, kindOf } from "./kind.ts";
import { about, base, thumbURL } from "./words.ts";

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
        <FileBox
          key={f.path}
          icon={iconOf(f.path, f.mime)}
          name={base(f.path)}
          file
          line={about(f)}
          disabled={dim}
          onClick={() => openFile({ project, path: f.path })}
          testId="sent-file"
        />
      ))}
    </div>
  );
}
