import { useContext } from "react";
import { useHold } from "../../components/menu/useHold.ts";
import { ClientContext, useView } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { threadMenu } from "../actions/threadMenu.ts";

export function Speaker({ thread, title }: { thread: string; title: string }) {
  const c = useContext(ClientContext);
  const t = useView(thread ? [`thread:${thread}`] : [], (c) =>
    thread ? (c.core.thread(thread).thread ?? undefined) : undefined,
  );
  const hold = useHold(() => (c && thread ? threadMenu(c, thread, t) : null));
  if (!thread) return <span className="speaker">{title}</span>;
  return (
    <button
      {...hold}
      type="button"
      className="speaker"
      onClick={() => navigate(`/t/${thread}`)}
      data-testid="connector"
    >
      {title}
    </button>
  );
}
