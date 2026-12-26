import type { FileEntry } from "@app/protocol";
import type { ReactNode } from "react";
import { Listed } from "../chrome/Listed.tsx";

export function FileGroup({
  words,
  files,
  row,
}: {
  words: string;
  files: FileEntry[];
  row: (e: FileEntry) => ReactNode;
}) {
  if (!files.length) return null;
  return (
    <>
      <Listed words={words} />
      {files.map(row)}
    </>
  );
}
