import type { ReactNode } from "react";
import { type MoreItem, MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { Face } from "../../components/glass/index.ts";
import { clearLook } from "../../hooks/useLook.ts";

/** A sign-in, or a machine that wants to join. No chat asks for it, so its card stands in the middle of the page. */
export function InboxAlone({
  name,
  kind,
  menu,
  children,
}: {
  name: string;
  kind?: string;
  menu: MoreItem[];
  children: ReactNode;
}) {
  return (
    <Page
      kind="feed"
      title={name}
      face={clearLook}
      sub={kind}
      right={<MoreMenu testId="item-more" items={menu} />}
    >
      <div className="only-ask">
        <Face mood="ready" size={84} whole />
        <div className="card askcard">{children}</div>
      </div>
    </Page>
  );
}
