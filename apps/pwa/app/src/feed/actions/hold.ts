import type { Client, MarksVm } from "@app/client";
import type { MenuContent } from "../../components/menu/menu.ts";
import { toast } from "../../lib/toast.ts";
import { actions, given, type MessageRef } from "./actions.ts";

/** The message menu's contents (design system 45): reactions, Reply, Copy, Forward, Edit for yours, then Delete. */
export function messageMenu(c: Client, m: MessageRef, marks: MarksVm | undefined): MenuContent {
  return {
    testId: "message-menu",
    reactions: {
      given: (e) => given(marks, e),
      pick: (e) => actions.react(c, m, e, !given(marks, e)),
    },
    items: [
      { label: "Reply", icon: "reply", onSelect: () => actions.reply(m), testId: "message-reply" },
      {
        label: "Copy",
        icon: "copy",
        onSelect: () =>
          void navigator.clipboard
            .writeText(m.text)
            .then(() => toast("Copied"))
            .catch(() => toast("Couldn't copy")),
        testId: "message-copy",
      },
      { label: "Forward", icon: "forward", onSelect: () => actions.forward(m), testId: "message-forward" },
      ...(m.mine
        ? [
            {
              label: "Edit",
              icon: "pencil" as const,
              onSelect: () => actions.edit(m),
              testId: "message-edit",
            },
          ]
        : []),
      {
        label: "Delete",
        icon: "trash",
        danger: true,
        divider: true,
        onSelect: () => actions.remove(c, m),
        testId: "message-delete",
      },
    ],
  };
}
