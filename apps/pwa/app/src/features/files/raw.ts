import { useEffect, useState } from "react";
import { rawURL } from "../../components/files/words.ts";

export type Kind = "markdown" | "text" | "pdf" | "image" | "none";

const texty = new Set([
  "csv",
  "txt",
  "log",
  "json",
  "yaml",
  "yml",
  "toml",
  "go",
  "rs",
  "swift",
  "ts",
  "tsx",
  "js",
  "py",
  "sh",
  "sql",
  "html",
  "css",
]);
const pictures = new Set(["png", "jpg", "jpeg", "gif", "webp", "heic"]);

export const extOf = (name: string) => {
  const dot = name.lastIndexOf(".");
  return dot > 0 ? name.slice(dot + 1).toLowerCase() : "";
};

/** How the viewer shows a file (FileViewer.swift, kind): Markdown, text under 2 MB that reads as UTF-8, a PDF, an
 * image, or no preview. */
export function kindOf(name: string, mime: string, bytes: Uint8Array): { kind: Kind; text: string } {
  const ext = extOf(name);
  const read = () => {
    try {
      return new TextDecoder("utf-8", { fatal: true }).decode(bytes);
    } catch {
      return null;
    }
  };
  if (ext === "md" || ext === "markdown") return { kind: "markdown", text: read() ?? "" };
  if (ext === "pdf") return { kind: "pdf", text: "" };
  if (mime.startsWith("image/") || pictures.has(ext)) return { kind: "image", text: "" };
  const t =
    mime.startsWith("text/") ||
    mime.includes("json") ||
    mime.includes("xml") ||
    mime.includes("javascript") ||
    texty.has(ext);
  const text = t && bytes.length < 2 << 20 ? read() : null;
  return text === null ? { kind: "none", text: "" } : { kind: "text", text };
}

export interface Raw {
  kind: Kind;
  text: string;
  /** A local address for the bytes, for a PDF or an image. */
  url: string;
}

/** A file's bytes at a version (0: the current one); a 404 reads as gone. */
export function useRaw(project: string, path: string, version: number) {
  const [raw, setRaw] = useState<Raw | null>(null);
  const [err, setErr] = useState("");
  const [n, setN] = useState(0);
  useEffect(() => {
    let live = true;
    let url = "";
    setRaw(null);
    setErr("");
    fetch(rawURL(project, path, version))
      .then(async (r) => {
        if (!r.ok)
          throw new Error(r.status === 404 ? "It’s no longer there." : "The server isn’t responding.");
        const blob = await r.blob();
        const bytes = new Uint8Array(await blob.arrayBuffer());
        const k = kindOf(path.split("/").at(-1) ?? path, blob.type, bytes);
        if (!live) return;
        if (k.kind === "pdf" || k.kind === "image") url = URL.createObjectURL(blob);
        setRaw({ ...k, url });
      })
      .catch((e: Error) => live && setErr(e.message));
    return () => {
      live = false;
      if (url) URL.revokeObjectURL(url);
    };
  }, [project, path, version, n]);
  return { raw, err, retry: () => setN((x) => x + 1) };
}
