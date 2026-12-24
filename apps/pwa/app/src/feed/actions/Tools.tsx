import type { MarksVm } from "@app/client";
import { Icon, type IconName } from "@app/ui";
import { type MouseEvent, useContext } from "react";
import { useCopy } from "../../components/form/CopyButton.tsx";
import { openMenu, toggles } from "../../components/menu/menu.ts";
import { useWide } from "../../hooks/page/useWide.ts";
import { ClientContext } from "../../hooks/useClient.ts";
import { actions, type MessageRef } from "./actions.ts";
import { messageMenu } from "./menu.ts";

type Press = (e: MouseEvent<HTMLElement>) => void;

export function Tools({ m, marks }: { m: MessageRef; marks?: MarksVm }) {
  const c = useContext(ClientContext);
  const desk = useWide();
  const { done, copy } = useCopy(m.text);
  if (!desk || !c || !m.text) return null;
  const all = () => messageMenu(c, m, marks);
  return (
    <span className="glass mtools" role="toolbar" aria-label="Message actions" data-testid="message-actions">
      <Tool
        label="React"
        icon="smile"
        id="hover-react"
        run={(e) =>
          toggles(e.currentTarget) &&
          openMenu({ from: e.currentTarget, items: [], reactions: all().reactions, testId: "react-menu" })
        }
      />
      <Tool label="Reply" icon="reply" id="hover-reply" run={() => actions.reply(m)} />
      <Tool label={done ? "Copied" : "Copy"} icon={done ? "check" : "copy"} id="hover-copy" run={copy} />
      <Tool
        label="More"
        icon="more"
        id="hover-more"
        run={(e) => toggles(e.currentTarget) && openMenu({ from: e.currentTarget, ...all() })}
      />
    </span>
  );
}

function Tool({ label, icon, run, id }: { label: string; icon: IconName; run: Press; id: string }) {
  return (
    <button type="button" aria-label={label} title={label} onClick={run} data-testid={id}>
      <Icon name={icon} size={15} />
    </button>
  );
}
