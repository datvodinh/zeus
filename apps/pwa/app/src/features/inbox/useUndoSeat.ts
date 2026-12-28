import { type RefObject, useLayoutEffect } from "react";
import { isSettingsPath, usePath } from "../../lib/router.ts";
import { seatToast } from "../../lib/toast.ts";
import { sized } from "../../lib/window/sized.ts";

const OVER = 10;
const FOOT = 20;

/** Undo stands in the middle of the page and over the box of the question that is open, so it never covers the next answer. */
export function useUndoSeat(page: RefObject<HTMLElement | null>, open?: string) {
  const covered = isSettingsPath(usePath());
  useLayoutEffect(() => {
    const stage = page.current?.closest<HTMLElement>(".stage");
    if (!stage || covered) return;
    const dock = page.current?.querySelector<HTMLElement>(".dockwrap");
    const seat = () =>
      seatToast({
        x: stage.offsetLeft + stage.offsetWidth / 2,
        low: dock ? stage.offsetHeight - dock.offsetTop + OVER : FOOT,
      });
    const ends = [stage, dock].flatMap((el) => (el ? [sized(el, seat)] : []));
    return () => {
      for (const end of ends) end();
      seatToast(null);
    };
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- another item has another box
  }, [page, open, covered]);
}
