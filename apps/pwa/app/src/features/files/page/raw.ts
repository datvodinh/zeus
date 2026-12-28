import { useEffect, useState } from "react";
import { type FileKind, kindOf } from "../../../components/files/kind.ts";
import { base, rawURL } from "../../../components/files/words.ts";
import { refusalOf, whyOf } from "../../../lib/why.ts";

const MOST = 2 << 20;

export interface Raw {
  kind: FileKind;
  text: string;
  url: string;
}

export function readAs(name: string, mime: string, bytes: Uint8Array): { kind: FileKind; text: string } {
  const kind = kindOf(name, mime);
  if (kind === "picture" || kind === "pdf" || kind === "archive" || kind === "other")
    return { kind, text: "" };
  if (kind !== "doc" && bytes.length >= MOST) return { kind: "other", text: "" };
  try {
    return { kind, text: new TextDecoder("utf-8", { fatal: true }).decode(bytes) };
  } catch {
    return { kind: "other", text: "" };
  }
}

export function useRaw(project: string, path: string, version: number, stamp: number) {
  const at = `${project}:${path}:${version}`;
  const [raw, setRaw] = useState<(Raw & { at: string }) | null>(null);
  const [err, setErr] = useState("");
  const [n, setN] = useState(0);
  useEffect(() => {
    let live = true;
    let url = "";
    setErr("");
    fetch(rawURL(project, path, version))
      .then(async (r) => {
        if (!r.ok) throw await refusalOf(r);
        const blob = await r.blob();
        const read = readAs(base(path), blob.type, new Uint8Array(await blob.arrayBuffer()));
        if (!live) return;
        if (read.kind === "pdf" || read.kind === "picture") url = URL.createObjectURL(blob);
        setRaw({ ...read, url, at });
      })
      .catch((e: Error) => live && setErr(whyOf(e)));
    return () => {
      live = false;
      if (url) URL.revokeObjectURL(url);
    };
  }, [at, project, path, version, stamp, n]);
  return { raw: raw?.at === at ? raw : null, err, retry: () => setN((x) => x + 1) };
}
