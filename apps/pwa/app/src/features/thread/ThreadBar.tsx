import type { ThreadView } from "@app/client";
import { Icon } from "@app/ui";
import type { ReactNode } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { Mark, markOf } from "../../components/thread/Mark.tsx";
import { ThreadsButton } from "../../components/thread/ThreadsButton.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { usePlace } from "../../hooks/usePlace.ts";
import { clock } from "../../lib/format.ts";

const words: Record<string, string> = {
  working: "Working",
  needs_you: "Needs you",
  review_ready: "Review ready",
  done: "Done",
  failed: "Failed",
  paused: "Paused",
};

export interface ThreadMenuItem {
  label: string;
  onClick: () => void;
  testId: string;
}

/**
 * A thread's bar (design system v2.1, mac-spec The pane): the back circle, then a glass capsule with the thread's mark,
 * its title and which of the project's threads it is ("3/3"), and the ··· menu. In the Mac's pane the ··· menu and the
 * threads button sit on the toolbar line above, at the window's edge. The status line sits under it: the mark's word and the time it last moved.
 */
export function ThreadBar({ tv, back, menu }: { tv: ThreadView; back: string; menu: ThreadMenuItem[] }) {
  const c = useClient();
  const place = usePlace();
  const t = tv.thread;
  const all = t ? c.core.threads(t.project).toSorted((a, b) => a.createdMs - b.createdMs) : [];
  const at = t ? all.findIndex((x) => x.id === t.id) : -1;
  const capsule = (
    <span className="tcap glass" data-testid="thread-capsule">
      {t && <Mark kind={markOf(t)} />}
      <b data-testid="title">{t?.title ?? ""}</b>
      {at >= 0 && all.length > 1 && (
        <small>
          {at + 1}/{all.length}
        </small>
      )}
    </span>
  );
  return (
    <>
      {place === "pane" && (
        <div className="tbar ptbar">
          <span className="tl" />
          <span className="tt" />
          <span className="tr">
            {t && <MoreMenu testId="thread-more" items={menu} />}
            {t && <ThreadsButton project={t.project} />}
          </span>
        </div>
      )}
      <div className="thbar">
        <Back to={back} />
        {capsule}
        {place !== "pane" && t && <MoreMenu testId="thread-more" items={menu} />}
      </div>
      {t && (
        <div className="chat-status" data-testid="thread-status">
          {t.state === "done" || t.state === "review_ready" ? (
            <Icon name="check" size="xs" />
          ) : (
            <Mark kind={markOf(t)} />
          )}
          <span>
            {t.state === "working" && !t.active ? "Idle" : (words[t.state] ?? "")} ·{" "}
            <span className="mono">{clock(t.updatedMs)}</span>
          </span>
        </div>
      )}
    </>
  );
}

/** A computer thread's screen as a 72 strip under the status line (design system v2.1): a thumbnail, the computer,
 * its last step, and the button that opens it big. A thread that works in a terminal has no strip: its calls are
 * lines in the conversation. Until a working computer thread's screen starts, the strip waits and opens nothing. */
export function ScreenStrip({ tv, face, onOpen }: { tv: ThreadView; face?: ReactNode; onOpen: () => void }) {
  const t = tv.thread;
  const waiting = !tv.screen;
  if (waiting && !(t?.needsKind === "computer" && t.state === "working")) return null;
  const machine = tv.runs.at(-1)?.machineName ?? "";
  const caption = tv.screen?.caption || (waiting && machine ? "Starting the screen" : "");
  return (
    <div className="sstrip" data-testid="screen-strip">
      <div className="sthumb">{face}</div>
      <div className="stext">
        <b>
          {waiting && !machine ? "Waiting for a computer" : ["Screen", machine].filter(Boolean).join(" · ")}
        </b>
        {caption && <small>{caption}</small>}
      </div>
      <button
        type="button"
        className="gbtn glass"
        aria-label="Open the Screen"
        onClick={onOpen}
        disabled={waiting}
        data-testid="screen-open"
      >
        <Icon name="expand" size="s" />
      </button>
    </div>
  );
}
