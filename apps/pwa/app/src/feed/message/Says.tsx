import type { MarksVm } from "@app/client";
import { cx } from "@app/ui";
import { type ReactNode, useContext } from "react";
import { reactions } from "../../components/menu/ContextMenu.tsx";
import { useHold } from "../../components/menu/useHold.ts";
import { ClientContext } from "../../hooks/useClient.ts";
import { chips, type MessageRef } from "../actions/actions.ts";
import { MarkLine, Reactions, ReplyQuote } from "../actions/Marks.tsx";
import { messageMenu } from "../actions/menu.ts";
import { Tools } from "../actions/Tools.tsx";

export function Says({
  m,
  marks,
  plain,
  speaker,
  testId,
  children,
}: {
  m: MessageRef;
  marks?: MarksVm;
  plain?: boolean;
  speaker?: ReactNode;
  testId?: string;
  children: ReactNode;
}) {
  const c = useContext(ClientContext);
  const hold = useHold(() => (c && m.text ? messageMenu(c, m, marks) : null));
  const hangs = chips(marks, reactions).length > 0;
  return (
    <>
      <div
        {...hold}
        className={cx(plain ? "plainsay" : "card says voice", hangs && "hangs")}
        data-testid={testId}
      >
        {!plain && <Tools m={m} marks={marks} />}
        {speaker}
        <ReplyQuote marks={marks} />
        {children}
        {hangs && <Reactions m={m} marks={marks} />}
      </div>
      <MarkLine marks={marks} theirs />
    </>
  );
}
