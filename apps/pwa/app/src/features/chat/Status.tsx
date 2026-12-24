import type { ThreadVm } from "@app/client";
import type { Project } from "@app/protocol";
import type { ReactNode } from "react";
import { stateOf } from "../../components/thread/state.ts";
import { count } from "../../lib/format.ts";
import { repoLine } from "../../lib/repos.ts";
import type { Host } from "./host.ts";

export interface StatusOf {
  p?: Project;
  host: Host;
  threads: ThreadVm[];
}

export function troubleOf({ p, host }: StatusOf): { id: string; words: string } | null {
  if (p?.lostWith) return { id: "coordinator-lost", words: "Its machine was removed" };
  if (host.restoring) return { id: "coordinator-restoring", words: `Restoring on ${host.restoring}` };
  if (host.moving && host.name) return { id: "coordinator-moving", words: `Moving to ${host.name}` };
  if (host.away && host.name) return { id: "coordinator-away", words: `${host.name} is offline` };
  return null;
}

export function Status(s: StatusOf): ReactNode {
  const trouble = troubleOf(s);
  const working = s.threads.filter((t) => stateOf(t) === "busy").length;
  const { name, standsIn } = s.host;
  return (
    <span data-testid="chat-status">
      {trouble ? (
        <span data-testid={trouble.id}>{trouble.words}</span>
      ) : working > 0 ? (
        <span data-testid="status-working">{count(working, "thread")} at work</span>
      ) : standsIn && name ? (
        <span data-testid="coordinator-standby-line">
          On {name} until {standsIn} is back
        </span>
      ) : (
        s.p?.repository || repoLine(s.p?.repos ?? [])
      )}
    </span>
  );
}
