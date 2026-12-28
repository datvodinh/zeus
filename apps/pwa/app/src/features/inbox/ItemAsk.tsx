import type { AnswerVm } from "@app/client";
import type { Look } from "@app/ui";
import type { ReactNode } from "react";
import { Ask } from "../../feed/question/Ask.tsx";
import type { Item } from "./items.ts";
import { LoginAsk } from "./LoginAsk.tsx";
import { type Decide, StepAsk } from "./StepAsk.tsx";

export function ItemAsk({
  it,
  who,
  look,
  at,
  alone,
  onAnswer,
  decide,
  onClose,
}: {
  it: Item;
  who?: ReactNode;
  look?: Look;
  at?: ReactNode;
  /** It stands on a page of its own (`InboxAlone`). */
  alone?: boolean;
  onAnswer: (answers: AnswerVm[]) => void;
  decide: Decide;
  onClose: () => void;
}) {
  switch (it.kind) {
    case "question":
      return <Ask key={it.id} q={it.q} from="inbox" {...{ who, look, at }} onDone={onAnswer} />;
    case "step":
      return <StepAsk key={it.id} a={it.a} {...{ who, look, at, alone, decide }} />;
    case "login":
      return <LoginAsk key={it.id} l={it.l} {...{ who, at, onClose }} />;
  }
}
