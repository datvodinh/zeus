import type { ReactNode } from "react";
import { areOffline, useHostOff } from "../../hooks/machines/useOff.ts";
import { useLook } from "../../hooks/useLook.ts";
import { Nothing } from "./Nothing.tsx";

export function Empty({
  project,
  words,
  item,
  children,
  testId,
}: {
  project: string;
  words: string;
  item: string;
  children?: ReactNode;
  testId: string;
}) {
  const look = useLook(project);
  const off = useHostOff(project);
  if (off) return <Nothing look={look} mood="sleep" words={areOffline([off])} testId={testId} />;
  return (
    <Nothing look={look} item={item} words={words} testId={testId}>
      {children}
    </Nothing>
  );
}
