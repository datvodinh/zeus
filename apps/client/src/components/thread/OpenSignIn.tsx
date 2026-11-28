import type { ThreadVm } from "@app/client";
import { navigate } from "../../lib/router.ts";

// OpenSignIn jumps to the Inbox Sign In item a thread waits on.
export function OpenSignIn({ t }: { t: ThreadVm }) {
  if (t.state !== "needs_you" || !t.signIn) return null;
  return (
    <button
      type="button"
      className="chip pri"
      onClick={(e) => {
        e.stopPropagation();
        navigate(`/inbox/${encodeURIComponent(t.signIn)}`);
      }}
      data-testid="open-sign-in"
    >
      Open Sign In
    </button>
  );
}
