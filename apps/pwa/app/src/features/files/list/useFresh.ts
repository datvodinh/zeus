import type { FileEntry } from "@app/protocol";
import { useEffect, useRef, useState } from "react";
import { isDir } from "../../../components/files/words.ts";

const LIT_MS = 2000;
const mark = (e: FileEntry) => `${e.path}@${e.version}`;

export function useFresh(files: FileEntry[] | undefined): ReadonlySet<string> {
  const seen = useRef<Set<string> | null>(null);
  const [fresh, setFresh] = useState<ReadonlySet<string>>(new Set());
  useEffect(() => {
    if (!files) return;
    const before = seen.current;
    seen.current = new Set(files.map(mark));
    if (!before) return;
    const lit = files.filter((e) => !isDir(e) && !before.has(mark(e))).map((e) => e.path);
    if (!lit.length) return;
    setFresh(new Set(lit));
    const t = setTimeout(() => setFresh(new Set()), LIT_MS);
    return () => clearTimeout(t);
  }, [files]);
  return fresh;
}
