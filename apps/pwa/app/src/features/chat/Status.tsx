import type { Project } from "@app/protocol";
import type { ReactNode } from "react";
import { count } from "../../lib/format.ts";
import { repoLine } from "../../lib/repos.ts";
import type { Host } from "./host.ts";

interface StatusOf {
  p?: Project;
  host: Host;
}

export function troubleOf({ p, host }: StatusOf): { id: string; words: string } | null {
  if (p?.lostWith) return { id: "coordinator-lost", words: "Its machine was removed" };
  if (host.restoring) return { id: "coordinator-restoring", words: `Restoring on ${host.restoring}` };
  if (host.moving && host.name) return { id: "coordinator-moving", words: `Moving to ${host.name}` };
  if (host.away && host.name) return { id: "coordinator-away", words: `${host.name} is offline` };
  return null;
}

export function Status({ busy, ...s }: StatusOf & { busy: number }): ReactNode {
  const trouble = troubleOf(s);
  const { name, standsIn } = s.host;
  return (
    <span data-testid="chat-status">
      {trouble ? (
        <span data-testid={trouble.id}>{trouble.words}</span>
      ) : busy > 0 ? (
        <span data-testid="status-working">{count(busy, "thread")} at work</span>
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
