import type { Client, MarksVm } from "@app/client";
import type { MenuContent } from "../../components/menu/menu.ts";
import { toast } from "../../lib/toast.ts";
import { actions, given, type MessageRef } from "./actions.ts";

export const copyWords = (text: string) => navigator.clipboard.writeText(text);

export function messageMenu(c: Client, m: MessageRef, marks: MarksVm | undefined): MenuContent {
  return {
    testId: "message-menu",
    reactions: {
      given: (e) => given(marks, e),
      pick: (e) => actions.react(c, m, e, !given(marks, e)),
    },
    items: [
      { label: "Reply", onSelect: () => actions.reply(m), testId: "message-reply" },
      {
        label: "Copy",
        onSelect: () =>
          void copyWords(m.text).then(
            () => toast("Copied"),
            () => toast("Couldn’t copy"),
          ),
        testId: "message-copy",
      },
      ...(m.mine ? [{ label: "Edit", onSelect: () => actions.edit(m), testId: "message-edit" }] : []),
      { label: "Forward", onSelect: () => actions.forward(m), testId: "message-forward" },
      {
        label: "Delete",
        danger: true,
        divider: true,
        onSelect: () => actions.remove(c, m),
        testId: "message-delete",
      },
    ],
  };
}
