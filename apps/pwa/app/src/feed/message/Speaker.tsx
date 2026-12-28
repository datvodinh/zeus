import type { At } from "../at.ts";
import { Curve } from "./Curve.tsx";
import { ThreadName } from "./ThreadName.tsx";

/** Who said the words under it, when it was not the coordinator. */
export function Speaker({ at, thread, title }: { at: At; thread: string; title: string }) {
  if (!thread)
    return (
      <span className="curved" data-side="above" data-testid="from-line">
        <Curve side="above" />
        <span className="one">{title}</span>
      </span>
    );
  return (
    <ThreadName
      id={thread}
      title={title}
      thread={at.threads.find((t) => t.id === thread)}
      side="above"
      testId="connector"
    />
  );
}
