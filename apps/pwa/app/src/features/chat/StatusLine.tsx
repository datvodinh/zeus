import type { ChatView } from "@app/client";
import { Icon } from "@app/ui";
import { Mark } from "../../components/thread/Mark.tsx";
import { useConnection } from "../../hooks/useClient.ts";

/**
 * The line under the chat's bar (design system 40, ChatStatusLine): "All quiet" with a check, or how many threads
 * work (a white dot) and how many need you (the accent square); while the coordinator's computer is off or being
 * restored, that instead. 16 (x 0.9 on the Mac), centered.
 */
export function StatusLine({
  chat,
  away = "",
  standby = "",
  restoring = "",
}: {
  chat: ChatView;
  away?: string;
  standby?: string;
  restoring?: string;
}) {
  const conn = useConnection();
  const down = conn === "offline";
  const working = chat.threads.filter((t) => t.state === "working").length;
  const open = chat.items.filter((i) => i.type === "question" && i.question.state === "open").length;
  const needs = Math.max(open, chat.threads.filter((t) => t.state === "needs_you").length);
  const dot = <span className="sdot-sep">·</span>;
  return (
    <div className="chat-status" data-testid="chat-status">
      {down ? (
        <>
          <Icon name="offline" size="xs" />
          <span>Offline</span>
          {needs > 0 && dot}
        </>
      ) : restoring ? (
        <>
          <Mark kind="running" />
          <span data-testid="coordinator-restoring">Restoring on {restoring}</span>
          {needs > 0 && dot}
        </>
      ) : away ? (
        <>
          <Mark kind="offline" />
          <span data-testid="coordinator-away">{away} is offline</span>
          {needs > 0 && dot}
        </>
      ) : working === 0 && needs === 0 && standby ? (
        <span data-testid="coordinator-standby-line">{standby}</span>
      ) : working === 0 && needs === 0 ? (
        <>
          <Icon name="check" size="xs" />
          <span>All quiet</span>
        </>
      ) : null}
      {working > 0 && !down && !away && (
        <>
          <i className="sworking" />
          <span data-testid="status-working">{working} working</span>
        </>
      )}
      {working > 0 && needs > 0 && !down && !away && dot}
      {needs > 0 && (
        <>
          <i className="sneeds" />
          <b data-testid="status-needs">{needs} needs you</b>
        </>
      )}
    </div>
  );
}
