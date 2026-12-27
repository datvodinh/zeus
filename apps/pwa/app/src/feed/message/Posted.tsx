import type { Item } from "@app/client";
import { useContext } from "react";
import type { MenuContent } from "../../components/menu/menu.ts";
import { outbox, type Post } from "../../components/upload/outbox.ts";
import { uploads } from "../../components/upload/uploads.ts";
import { ClientContext, useClient, useConnection } from "../../hooks/useClient.ts";
import { because } from "../../lib/why.ts";

const none: never[] = [];

export function postItem(p: Post): Extract<Item, { type: "message" }> {
  return {
    type: "message",
    id: p.id,
    tsMs: p.atMs,
    author: "human",
    authorName: "",
    text: p.text,
    threadRefs: none,
    approvalRefs: none,
    outputs: none,
    files: uploads.of(p.files).map((it) => ({
      path: it.path || it.name,
      size: it.size,
      mime: it.mime,
      preview: it.preview,
    })),
    artifacts: none,
    thread: "",
    threadTitle: "",
  };
}

export function usePostMenu(p: Post | undefined, onEdit?: (text: string) => void) {
  const c = useContext(ClientContext);
  if (!p) return undefined;
  return (): MenuContent | null =>
    c && p.state === "failed"
      ? {
          testId: "post-menu",
          items: [
            { label: "Try Again", onSelect: () => outbox.retry(c, p.id), testId: "post-retry" },
            { label: "Edit", onSelect: () => onEdit?.(outbox.take(p.id)), testId: "post-edit" },
            {
              label: "Delete",
              danger: true,
              divider: true,
              onSelect: () => outbox.drop(p.id),
              testId: "post-delete",
            },
          ],
        }
      : null;
}

export function PostLine({ p }: { p: Post }) {
  const c = useClient();
  const offline = useConnection() !== "open";
  if (p.state === "failed")
    return (
      <button
        type="button"
        className="under red"
        onClick={() => outbox.retry(c, p.id)}
        data-testid="post-failed"
      >
        {because("Not sent", p.why)}. Try Again
      </button>
    );
  const rises = uploads.of(p.files).some((it) => it.state === "uploading");
  const words = offline ? "Sends when you’re back online" : rises ? "Uploading" : "";
  return words ? <p className="under">{words}</p> : null;
}
