import type { ThreadView } from "@app/client";
import { cx } from "@app/ui";
import { stateOf } from "../../../components/thread/state.ts";
import { nice } from "../../../lib/format.ts";
import { statusOf } from "../plan.ts";
import { ScreenStrip, showsScreen } from "./ScreenStrip.tsx";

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
  if (!tv.thread) return null;
  const is = stateOf(tv.thread, asks);
  const words = nice(statusOf(tv, is));
  return (
    <>
      <p className={cx("status t-sub num one", is === "asks" && "asks", covered && "off")}>
        <span key={words} data-testid="thread-status">
          {words}
        </span>
      </p>
      {showsScreen(tv, is) && <ScreenStrip tv={tv} is={is} onOpen={onScreen} />}
    </>
  );
}
