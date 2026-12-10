import { useState } from "react";
import type { IconName } from "../../icons.ts";
import { Icon } from "../basics/Icon.tsx";

export type FileGlyph = "folder" | "trash" | "code" | "image" | "doc";

const code = new Set([
  "csv",
  "json",
  "js",
  "ts",
  "tsx",
  "jsx",
  "go",
  "rs",
  "swift",
  "py",
  "sh",
  "yaml",
  "yml",
  "toml",
  "sql",
  "html",
  "css",
  "xml",
]);
const pictures = new Set(["png", "jpg", "jpeg", "gif", "webp", "heic"]);

/** The glyph for a file's name, as the Apple apps pick it: code, a picture or a page. */
export function fileGlyph(name: string): FileGlyph {
  const dot = name.lastIndexOf(".");
  const ext = dot > 0 ? name.slice(dot + 1).toLowerCase() : "";
  if (code.has(ext)) return "code";
  if (pictures.has(ext)) return "image";
  return "doc";
}

const icons: Record<FileGlyph, IconName> = {
  folder: "folder",
  trash: "trash",
  code: "code",
  image: "image",
  doc: "doc",
};

/** The square on the left of a file row (the Apple apps' FileIcon): an image's thumbnail, else the kind's glyph. */
export function FileIcon({ glyph, src, side = 44 }: { glyph: FileGlyph; src?: string; side?: number }) {
  const [broken, setBroken] = useState(false);
  return (
    <span className="ficon" style={{ width: side, height: side }} aria-hidden="true" data-glyph={glyph}>
      {src && !broken ? (
        <img src={src} alt="" loading="lazy" onError={() => setBroken(true)} />
      ) : (
        <Icon name={icons[glyph]} size={side > 60 ? "l" : undefined} />
      )}
    </span>
  );
}
