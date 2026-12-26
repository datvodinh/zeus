import type { StepRowVm } from "@app/client";
import { useState } from "react";

export function StepPicture({ thread, step }: { thread: string; step: StepRowVm }) {
  const [gone, setGone] = useState(false);
  if (gone) return null;
  return (
    <img
      className="step-pic"
      src={`/v1/threads/${encodeURIComponent(thread)}/steps/${step.index}`}
      alt={step.label}
      loading="lazy"
      draggable={false}
      onError={() => setGone(true)}
      data-testid="step-picture"
    />
  );
}
