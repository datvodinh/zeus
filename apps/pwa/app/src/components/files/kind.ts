import type { IconName } from "@app/ui";

export type FileKind = "picture" | "doc" | "table" | "text" | "pdf" | "other";

const texty = new Set(
  "txt log json yaml yml toml go rs swift ts tsx js jsx mjs py rb java kt c h cpp sh sql html css xml ini env".split(
    " ",
  ),
);
const pictures = new Set("png jpg jpeg gif webp heic svg".split(" "));

export const extOf = (name: string) => {
  const dot = name.lastIndexOf(".");
  return dot > 0 ? name.slice(dot + 1).toLowerCase() : "";
};

export function kindOf(name: string, mime: string): FileKind {
  const ext = extOf(name);
  if (ext === "md" || ext === "markdown") return "doc";
  if (ext === "csv" || ext === "tsv") return "table";
  if (ext === "pdf") return "pdf";
  if (mime.startsWith("image/") || pictures.has(ext)) return "picture";
  const reads = mime.startsWith("text/") || /json|xml|javascript/.test(mime) || texty.has(ext);
  return reads ? "text" : "other";
}

const plain = new Set(["", "txt", "log"]);

export function iconOf(name: string, mime = ""): IconName {
  switch (kindOf(name, mime)) {
    case "picture":
      return "image";
    case "table":
      return "table";
    case "pdf":
      return "pdf";
    case "text":
      return plain.has(extOf(name)) ? "docText" : "code";
    case "doc":
      return "docText";
    case "other":
      return "doc";
  }
}
