import type { ThreadView } from "@app/client";
import { cx, Icon, LiveScreen, useDesk } from "@app/ui";
import type { Is } from "../../../components/thread/state.ts";
import { threadNow } from "../../../feed/now.ts";
import { useScreen } from "../../../hooks/machines/useScreen.ts";
import { machineOf, stepOf } from "../plan.ts";

export const showsScreen = ({ screen, thread }: Pick<ThreadView, "screen" | "thread">, is: Is): boolean =>
  screen
    ? screen.live || is !== "done"
    : thread?.needsKind === "computer" && (is === "busy" || is === "waits");

function doing(tv: ThreadView, is: Is): string {
  if (is === "asks") return "Waits for you";
  const step = stepOf(tv);
  if (is === "failed") return step ? `Stopped at step ${step.at} of ${step.of}` : "Stopped";
  if (!tv.screen) return "Starting the screen";
  return tv.screen.caption || (tv.thread ? threadNow(tv, tv.thread, false, false).words : "");
}

export function ScreenStrip({ tv, is, onOpen }: { tv: ThreadView; is: Is; onOpen: () => void }) {
  const sc = tv.screen;
  const frame = useScreen(sc?.run, !!sc?.live);
  const on = machineOf(tv);
  const wide = useDesk();
  return (
    <div className="strip" data-testid="screen-strip">
      <button
        type="button"
        className={cx(wide ? "glass" : "card", "press")}
        aria-label={["Open the screen", on && `of ${on}`].filter(Boolean).join(" ")}
        disabled={!sc}
        onClick={onOpen}
        data-testid="screen-open"
      >
        <span className={cx("pic", (is === "asks" || is === "failed") && "off")}>
          <LiveScreen src={frame?.url} />
        </span>
        <span className="tt grow">
          <b className="t-strong one">{on || "Waiting for a machine"}</b>
          {on && <span className="t-sub t2 one">{doing(tv, is)}</span>}
        </span>
        {sc && <Icon name="expand" size={wide ? 14 : 17} className="t2" />}
      </button>
    </div>
  );
}
