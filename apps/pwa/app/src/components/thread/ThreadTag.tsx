import type { ThreadVm } from "@app/client";
import { navigate } from "../../lib/router.ts";
import { ThreadIcon } from "./ThreadIcon.tsx";

/** A thread named in a sentence (design system 68): a white pill with a hairline, its icon in the state's color and
 * its name in full ink. It never breaks across lines: a name wider than the line is cut at its end. */
export function ThreadTag({ id, title, thread }: { id: string; title: string; thread?: ThreadVm }) {
  return (
    <button type="button" className="ttag" onClick={() => navigate(`/t/${id}`)} data-testid="thread-tag">
      <ThreadIcon t={thread} />
      <span>{thread?.title || title}</span>
    </button>
  );
}
