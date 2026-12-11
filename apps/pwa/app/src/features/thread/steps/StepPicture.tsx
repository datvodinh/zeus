import type { StepRowVm } from "@app/client";
import { useState } from "react";
import { clock } from "../../../lib/format.ts";

/** The screen as it was after a computer step, in the live screen's place: its label, why and time, and Back to Live.
 * A picture that is gone (or a step that kept none) leaves the words alone. */
export function StepPicture({
  thread,
  step,
  onLive,
}: {
  thread: string;
  step: StepRowVm;
  onLive: () => void;
}) {
  const [gone, setGone] = useState("");
  const src = `/v1/threads/${encodeURIComponent(thread)}/steps/${step.index}`;
  const shown = step.hasPicture && gone !== src;
  return (
    <div className="spic" data-testid="step-picture">
      {shown && <img src={src} alt={step.label} onError={() => setGone(src)} />}
      <div className="spic-text">
        <div className="stext">
          <b>{step.label}</b>
          {step.why && <small>{step.why}</small>}
          <small className="mono">
            Step {step.index} · {clock(step.atMs)}
          </small>
        </div>
        <button type="button" className="mbtn" onClick={onLive} data-testid="back-to-live">
          Back to Live
        </button>
      </div>
    </div>
  );
}
