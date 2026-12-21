import type { MarksVm } from "@app/client";
import { YouMessage } from "@app/ui";
import { type ReactNode, useContext } from "react";
import { reactions } from "../../components/menu/ContextMenu.tsx";
import { useHold } from "../../components/menu/useHold.ts";
import { ClientContext } from "../../hooks/useClient.ts";
import type { MessageRef } from "./actions.ts";
import { chips } from "./actions.ts";
import { HoverActions } from "./HoverActions.tsx";
import { messageMenu } from "./hold.ts";
import { MarkLine, ReactionRow, ReplyQuote } from "./Marks.tsx";

/** Words on the page (the agent's own writing in its thread) or in a gray bubble (a message from the coordinator,
 * a thread or a peer) that open the message menu, with their reactions under. On the desk the pointer over them
 * shows `HoverActions`. */
export function HeldText({
  m,
  marks,
  testId,
  bubble = false,
  label,
  children,
}: {
  m: MessageRef;
  marks?: MarksVm;
  testId?: string;
  /** A message: its words sit in a gray bubble (design system 67 and 68). */
  bubble?: boolean;
  /** Who the bubble is from, on top of its words: a thread's label, a peer's name. */
  label?: ReactNode;
  children: ReactNode;
}) {
  const c = useContext(ClientContext);
  const hold = useHold(() => (c && m.text ? messageMenu(c, m, marks) : null));
  return (
    <>
      <div className={bubble ? "ctext held cbub" : "ctext held"} data-testid={testId} {...hold}>
        {label}
        <ReplyQuote marks={marks} />
        {children}
        <HoverActions m={m} marks={marks} />
      </div>
      <ReactionRow marks={marks} m={m} />
      <MarkLine marks={marks} />
    </>
  );
}

/** Your bubble with its menu, the message it answers, and its reactions hanging off it. */
export function HeldYou({
  m,
  marks,
  text,
  quote,
}: {
  m: MessageRef;
  marks?: MarksVm;
  text: ReactNode;
  quote?: ReactNode;
}) {
  const c = useContext(ClientContext);
  const hold = useHold(() => (c ? messageMenu(c, m, marks) : null));
  const hang = chips(marks, reactions).length > 0;
  return (
    <>
      <YouMessage
        text={text}
        quote={quote}
        bubble={hold}
        reply={
          <>
            <HoverActions m={m} marks={marks} />
            <ReplyQuote marks={marks} />
          </>
        }
        chips={hang ? <ReactionRow marks={marks} m={m} hang /> : undefined}
      />
      <MarkLine marks={marks} mine />
    </>
  );
}
