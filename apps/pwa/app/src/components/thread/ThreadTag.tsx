import type { ThreadVm } from "@app/client";
import { navigate } from "../../lib/router.ts";

export function ThreadTag({ id, title, thread }: { id: string; title: string; thread?: ThreadVm }) {
  return (
    <button type="button" className="tag" onClick={() => navigate(`/t/${id}`)} data-testid="thread-tag">
      {thread?.title || title}
    </button>
  );
}
