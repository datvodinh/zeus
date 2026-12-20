import type { MarksVm } from "@app/client";
import { Icon, type IconName } from "@app/ui";
import { type MouseEvent, useContext } from "react";
import { type MenuContent, openMenu } from "../../components/menu/menu.ts";
import { ClientContext } from "../../hooks/useClient.ts";
import { useWideWindow } from "../../hooks/useWide.ts";
import { toast } from "../../lib/toast.ts";
import { actions, type MessageRef } from "./actions.ts";
import { messageMenu } from "./hold.ts";

type Press = (e: MouseEvent<HTMLElement>) => void;

/** Opens a menu under the button that was pressed. */
function under(e: MouseEvent<HTMLElement>, content: MenuContent) {
  const r = e.currentTarget.getBoundingClientRect();
  openMenu({ ...content, x: r.left, y: r.bottom + 4, anchor: r, touch: false });
}

function Action({ label, icon, run, id }: { label: string; icon: IconName; run: Press; id: string }) {
  return (
    <button type="button" aria-label={label} title={label} onClick={run} data-testid={id}>
      <Icon name={icon} size="s" />
    </button>
  );
}

/** On the desk, the message under the pointer shows its menu's first actions one click away (design system 06, The
 * desk's pointer): React, Reply, Copy, and More, which opens the menu a right-click opens. A phone has the hold. */
export function HoverActions({ m, marks }: { m: MessageRef; marks?: MarksVm }) {
  const c = useContext(ClientContext);
  const desk = useWideWindow();
  if (!desk || !c || !m.text) return null;
  const all = () => messageMenu(c, m, marks);
  const copy = () =>
    void navigator.clipboard
      .writeText(m.text)
      .then(() => toast("Copied"))
      .catch(() => toast("Couldn't copy"));
  return (
    <span className="hact" role="toolbar" aria-label="Message actions" data-testid="message-actions">
      <Action
        label="React"
        icon="smile"
        run={(e) => under(e, { items: [], reactions: all().reactions, testId: "react-menu" })}
        id="hover-react"
      />
      <Action label="Reply" icon="reply" run={() => actions.reply(m)} id="hover-reply" />
      <Action label="Copy" icon="copy" run={copy} id="hover-copy" />
      <Action label="More" icon="more" run={(e) => under(e, all())} id="hover-more" />
    </span>
  );
}
