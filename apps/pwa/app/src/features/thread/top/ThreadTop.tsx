import type { ThreadView } from "@app/client";
import { cx, useDesk } from "@app/ui";
import { stateOf } from "../../../components/thread/state.ts";
import { nice } from "../../../lib/format.ts";
import { statusOf } from "../plan.ts";
import { ScreenStrip, showsScreen } from "./ScreenStrip.tsx";

export function ThreadStatus({ tv, asks }: { tv: ThreadView; asks: boolean }) {
  if (!tv.thread) return null;
  const is = stateOf(tv.thread, asks);
  const words = nice(statusOf(tv, is));
  return (
    <span key={words} className={cx("standing num", is === "asks" && "loud")} data-testid="thread-status">
      {words}
    </span>
  );
}

export function ThreadTop({
  tv,
  asks,
  covered,
  onScreen,
}: {
  tv: ThreadView;
  asks: boolean;
  covered: boolean;
  onScreen: () => void;
}) {
  const wide = useDesk();
  if (!tv.thread) return null;
  const is = stateOf(tv.thread, asks);
  return (
    <>
      {!wide && (
        <p className={cx("status t-sub one", covered && "off")}>
          <ThreadStatus tv={tv} asks={asks} />
        </p>
      )}
      {showsScreen(tv, is) && <ScreenStrip tv={tv} is={is} onOpen={onScreen} />}
    </>
  );
}
