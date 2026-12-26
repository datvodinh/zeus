import type { Item, QuestionVm } from "@app/client";
import { Icon } from "@app/ui";
import { type ReactNode, useEffect, useMemo, useState } from "react";
import { draftOf } from "../../lib/drafts.ts";
import { actions, useActions } from "../actions/actions.ts";
import { Ask, type AskProps } from "./Ask.tsx";
import { questionLine } from "./answers.ts";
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
  project: string;
  children: (tucked: ReactNode) => ReactNode;
} & Omit<AskProps, "q" | "onTuck">) {
  const q = open[0];
  const id = q?.id;
  const { replying, editing } = useActions();
  const busy = replying?.stream === stream || editing?.stream === stream;
  const [seen, setSeen] = useState(id);
  const [tucked, setTucked] = useState(() => !!draftOf(stream));
  if (id !== seen) {
    setSeen(id);
    setTucked(!!draftOf(stream));
  }
  useEffect(() => {
    setFront(project, id);
    return () => setFront(project, undefined);
  }, [project, id]);
  if (!q) return children(null);
  if (tucked || busy)
    return children(
      <button
        type="button"
        className="tucked"
        aria-expanded={false}
        onClick={() => {
          if (busy) actions.cancel();
          setTucked(false);
        }}
        data-testid="question-fold"
      >
        <span className="one grow">{questionLine(q)}</span>
        <Icon name="chevU" size={13} weight={2.6} />
      </button>,
    );
  return (
    <div className="glass dock asks">
      <Ask key={q.id} q={q} {...ask} onTuck={() => setTucked(true)} />
    </div>
  );
}
