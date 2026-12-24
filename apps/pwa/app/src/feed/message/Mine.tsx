import type { MarksVm } from "@app/client";
import { YouMessage } from "@app/ui";
import { type ReactNode, useContext } from "react";
import { reactions } from "../../components/menu/ContextMenu.tsx";
import type { MenuContent } from "../../components/menu/menu.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { ClientContext } from "../../hooks/useClient.ts";
import { chips, type MessageRef } from "../actions/actions.ts";
import { MarkLine, Reactions, ReplyQuote } from "../actions/Marks.tsx";
import { messageMenu } from "../actions/menu.ts";
import { Tools } from "../actions/Tools.tsx";

export function Mine({
  m,
  marks,
  text,
  quote,
  waiting,
  menu,
}: {
  m: MessageRef;
  marks?: MarksVm;
  text: ReactNode;
  quote?: ReactNode;
  waiting?: boolean;
  menu?: () => MenuContent | null;
}) {
  const c = useContext(ClientContext);
  const hold = useHold(menu ?? (() => (c ? messageMenu(c, m, marks) : null)));
  return (
    <>
      <YouMessage
        text={text}
        quote={quote}
        bubble={hold}
        waiting={waiting}
        reply={
          <>
            {!menu && <Tools m={m} marks={marks} />}
            <ReplyQuote marks={marks} />
          </>
        }
        chips={chips(marks, reactions).length > 0 && <Reactions m={m} marks={marks} />}
      />
      <MarkLine marks={marks} />
    </>
  );
}
