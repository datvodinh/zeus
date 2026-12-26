import type { RemoteState } from "@app/client";
import type { Machine } from "@app/protocol";
import { Dots, Icon } from "@app/ui";
import type { ReactNode } from "react";
import type { useRemote } from "./useRemote.ts";
import { cannot } from "./words.ts";

export interface RemoteProps {
  m: Machine;
  r: ReturnType<typeof useRemote>;
  state: RemoteState;
  leave: string;
  muted: boolean;
  setMuted: (on: boolean) => void;
}

/** What stands over the picture: the wait for the first one, why there is none, or that no new one comes. */
export function overPicture({ m, r, state }: Pick<RemoteProps, "m" | "r" | "state">): ReactNode {
  if (state.phase === "connecting")
    return (
      <div className="over">
        <Dots testId="remote-wait" />
      </div>
    );
  if (state.phase === "failed") {
    const why = cannot(m, state.reason, state.message);
    return (
      <div className="over" data-testid="remote-failed">
        <b>{why.title}</b>
        <span>{why.text}</span>
        <button type="button" className="mbtn" onClick={r.retry} data-testid="remote-retry">
          Try Again
        </button>
      </div>
    );
  }
  if (state.stalled)
    return (
      <div className="over" data-testid="remote-stalled">
        <b>No new picture</b>
        <span>{m.name} may be locked. Unlock it there.</span>
      </div>
    );
  return null;
}

export function Status({ driving, mods }: { driving: boolean; mods: string }) {
  return (
    <div className="ctl-status" data-testid="remote-status">
      <Icon name={driving ? "cursor" : "eye"} size="s" />
      {driving ? `You’re in control${mods ? ` · ${mods} held` : ""}` : "Watching"}
    </div>
  );
}
