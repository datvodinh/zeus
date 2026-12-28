import type { KindName } from "@app/ui";

export type FileKind = "picture" | "doc" | "table" | "text" | "pdf" | "archive" | "other";

/** What a text is called by its ending. */
const written: Record<string, string> = {
  txt: "Text",
  log: "Log",
  json: "JSON",
  yaml: "YAML",
  yml: "YAML",
  toml: "TOML",
  go: "Go",
  rs: "Rust",
  swift: "Swift",
  ts: "TypeScript",
  tsx: "TypeScript",
  js: "JavaScript",
  jsx: "JavaScript",
  mjs: "JavaScript",
  py: "Python",
  rb: "Ruby",
  java: "Java",
  kt: "Kotlin",
  c: "C",
  h: "C",
  cpp: "C++",
  sh: "Shell",
  sql: "SQL",
  html: "HTML",
  css: "CSS",
  xml: "XML",
  ini: "Settings",
  env: "Settings",
};
const pictures = new Set("png jpg jpeg gif webp heic svg".split(" "));
const archives = new Set("zip gz tgz tar bz2 xz zst 7z rar".split(" "));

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
  if (archives.has(ext)) return "archive";
  const reads = mime.startsWith("text/") || /json|xml|javascript/.test(mime) || Object.hasOwn(written, ext);
  return reads ? "text" : "other";
}

const plain = new Set(["", "txt", "log"]);

export function iconOf(name: string, mime = ""): KindName {
  switch (kindOf(name, mime)) {
    case "picture":
      return "photo";
    case "table":
      return "table";
    case "pdf":
      return "pdf";
    case "text":
      return plain.has(extOf(name)) ? "doc" : "code";
    case "doc":
      return "doc";
    case "archive":
      return "zip";
    case "other":
      return "file";
  }
}

/** What a file is, in a word. */
export function wordOf(name: string, mime = ""): string {
  switch (kindOf(name, mime)) {
    case "picture":
      return "Picture";
    case "table":
      return "Table";
    case "pdf":
      return "PDF";
    case "text":
      return written[extOf(name)] ?? "Text";
    case "doc":
      return "Document";
    case "archive":
      return "Archive";
    case "other":
      return "File";
  }
}
