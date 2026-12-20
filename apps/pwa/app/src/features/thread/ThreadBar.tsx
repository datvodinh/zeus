import type { ThreadView } from "@app/client";
import { Icon } from "@app/ui";
import type { ReactNode } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { ThreadIcon } from "../../components/thread/ThreadIcon.tsx";
import { ThreadsButton } from "../../components/thread/ThreadsButton.tsx";
import { usePlace } from "../../hooks/usePlace.ts";
import { useWideWindow } from "../../hooks/useWide.ts";
import { clock } from "../../lib/format.ts";
import { PlanCapsule } from "./PlanCapsule.tsx";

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

/** A thread's bar (design system 69; 03, The pane). On the desk one row: Back, the title with the plan under it
 * (`PlanCapsule`) over the status, then the ··· menu and the threads button. On a phone the back circle, the glass
 * capsule and the ··· menu, with the status line under them: the small icon, the state and when it last moved. */
export function ThreadBar({ tv, back, menu }: { tv: ThreadView; back: string; menu: ThreadMenuItem[] }) {
  const place = usePlace();
  const desk = useWideWindow();
  const t = tv.thread;
  if (desk)
    return (
      <div className="tbar ptbar thhead">
        <span className="tl">
          <Back to={back} />
        </span>
        <span className="tt">
          <PlanCapsule tv={tv} />
          {t && (
            <span className="chat-status" data-testid="thread-status">
              <ThreadIcon t={t} small />
              <span>
                {t.rested ? "Done" : (words[t.state] ?? "")} ·{" "}
                <span className="mono">{clock(t.updatedMs)}</span>
              </span>
            </span>
          )}
        </span>
        <span className="tr">
          {t && <MoreMenu testId="thread-more" items={menu} />}
          {t && place === "pane" && <ThreadsButton project={t.project} />}
        </span>
      </div>
    );
  return (
    <>
      <div className="thbar">
        <Back to={back} />
        <PlanCapsule tv={tv} />
        {t && <MoreMenu testId="thread-more" items={menu} />}
      </div>
      {t && (
        <div className="chat-status" data-testid="thread-status">
          <ThreadIcon t={t} small />
          <span>
            {t.rested ? "Done" : (words[t.state] ?? "")} · <span className="mono">{clock(t.updatedMs)}</span>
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
