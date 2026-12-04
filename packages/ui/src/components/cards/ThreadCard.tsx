import type { ReactNode } from "react";
import { cx } from "../../lib/cx.ts";
import { Icon } from "../basics/Icon.tsx";
import { Dots } from "../basics/Presence.tsx";
import { stateWords } from "./stateWords.ts";

export function ThreadCard({
  title,
  state,
  latest,
  screen,
  onClick,
  selected,
}: {
  title: string;
  state: string;
  latest: string;
  screen?: ReactNode;
  onClick?: () => void;
  selected?: boolean;
}) {
  return (
    <button
      type="button"
      className={cx("mcard", selected && "sel")}
      onClick={onClick}
      data-testid="thread-card"
      style={{ textAlign: "left" }}
    >
      <div className={cx("face", state === "done" && "off")}>{screen ?? <FaceFor state={state} />}</div>
      <div className="t">
        <b>{title}</b>
      </div>
      <small>{latest || stateWords[state] || state}</small>
    </button>
  );
}

function FaceFor({ state }: { state: string }) {
  if (state === "working") return <Dots />;
  if (state === "paused") return <Icon name="pause" size="l" />;
  if (state === "failed") return <Icon name="warn" size="l" />;
  if (state === "done" || state === "review_ready") return <Icon name="check" size="l" />;
  return <Icon name="doc" size="l" />;
}
