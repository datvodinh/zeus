import type { Item, QuestionVm } from "@app/client";
import { type ReactNode, useEffect, useMemo } from "react";
import { nice } from "../../lib/format.ts";
import { firstLine } from "../actions/actions.ts";
import { Ask, type AskProps } from "./Ask.tsx";
import { BoxOr } from "./BoxOr.tsx";
import { setFront } from "./front.ts";
import { useHeld } from "./held.ts";

export function useOpenQuestions(items: Item[]): QuestionVm[] {
  const held = useHeld();
  return useMemo(
    () =>
      items
        .flatMap((it) => (it.type === "question" && it.question.state === "open" ? [it.question] : []))
        .filter((q) => !held.has(q.id))
        .toSorted((a, b) => a.createdMs - b.createdMs),
    [items, held],
  );
}

export function AskOr({
  open,
  stream,
  project,
  children,
  ...ask
}: {
  open: QuestionVm[];
  stream: string;
  project?: string;
  children: (tucked: ReactNode) => ReactNode;
} & Omit<AskProps, "q" | "onTuck">) {
  const q = open[0];
  const id = q?.id;
  useEffect(() => {
    if (!project) return;
    setFront(project, id);
    return () => setFront(project, undefined);
  }, [project, id]);
  return (
    <BoxOr
      id={id}
      stream={stream}
      line={firstLine(nice(q?.items[0]?.prompt ?? ""))}
      renderAsk={(onTuck) => q && <Ask key={q.id} q={q} {...ask} onTuck={onTuck} />}
    >
      {children}
    </BoxOr>
  );
}
