import type { ThreadVm } from "@app/client";
import { Icon } from "@app/ui";
import { useContext } from "react";
import { useHold } from "../components/menu/useHold.ts";
import { ThreadIcon } from "../components/thread/ThreadIcon.tsx";
import { ClientContext } from "../hooks/useClient.ts";
import { navigate } from "../lib/router.ts";
import { threadMenu } from "./actions/threadMenu.tsx";

/** The line on top of a thread's bubble, or over its question (design system 68): the thread's icon, its name, the
 * time and a chevron. "<name> asks" with the needs-you icon while it asks. A click opens the thread; a right-click
 * or a hold peeks at it. */
export function ThreadLabel({
  thread,
  title,
  meta,
  asking = false,
  testId = "connector",
  t,
}: {
  thread: string;
  /** The thread, when the feed has it: its state and its peek. */
  t?: ThreadVm;
  title: string;
  meta: string;
  asking?: boolean;
  testId?: string;
}) {
  const c = useContext(ClientContext);
  const hold = useHold(() => (c && thread ? threadMenu(c, thread, t) : null));
  return (
    <button
      {...hold}
      type="button"
      className={asking ? "tlabel asking" : "tlabel"}
      onClick={() => thread && navigate(`/t/${thread}`)}
      aria-label={asking ? `${title}, needs you` : `${title}, ${meta}`}
      data-testid={testId}
    >
      <ThreadIcon t={t} look={asking ? "needs" : undefined} small />
      <b>{asking ? `${title} asks` : title}</b>
      <span>{meta}</span>
      <Icon name="chevR" size="xs" />
    </button>
  );
}
