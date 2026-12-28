import type { ThreadVm } from "@app/client";
import { cx } from "@app/ui";
import { useContext } from "react";
import { useHold } from "../../components/menu/useHold.ts";
import { ClientContext } from "../../hooks/useClient.ts";
import { navigate, usePath } from "../../lib/router.ts";
import { threadMenu } from "../actions/threadMenu.ts";
import { Curve, type Side } from "./Curve.tsx";

interface ThreadNameProps {
  id: string;
  title: string;
  /** What is known of it now. Its name may have changed since. */
  thread?: ThreadVm;
  side: Side;
  goesOn?: boolean;
  testId: string;
}

export function ThreadName({ id, title, thread, side, goesOn, testId }: ThreadNameProps) {
  const c = useContext(ClientContext);
  const hold = useHold(() => (c ? threadMenu(c, id, thread) : null));
  const path = usePath();
  const page = `/t/${id}`;
  const open = path === page || path.startsWith(`${page}/`);
  return (
    <button
      {...hold}
      type="button"
      className={cx("curved", open && "on")}
      onClick={() => navigate(page)}
      data-side={side}
      data-testid={testId}
      data-thread={id}
    >
      <Curve side={side} goesOn={goesOn} />
      <span className="one">{thread?.title || title || "Thread"}</span>
    </button>
  );
}
