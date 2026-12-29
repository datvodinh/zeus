import type { CSSProperties } from "react";
import { Rest } from "./rest.ts";

export const SPARE = 64;
export const OVER = 8;
/** As wide as a chat gets, however wide its page is (`--column` with an `--aside` at both of its sides). */
export const WIDEST = 776;

/** How wide a column is once it stands. What it holds takes that width at once, while the column is still on its way. */
export const goalOf = (width: number) => ({ "--goal": `${width}px` }) as CSSProperties;

/** For how wide a page its lines are while an edge beside it or that of the window is dragged, as in the apps (`FeedLines`).
 *  They break anew only when they no longer fit or have much room beside them, and stand in the middle between the two then. */
export function linesIn(room: number, lines: number): number {
  if (!lines) return room;
  if (room >= lines - OVER && room < lines + 2 * SPARE) return lines;
  return Math.max(Math.min(room, 1), room - SPARE);
}

type Columns = [HTMLElement | null, number][];

/** The goals of the columns beside an edge that is dragged. When it rests, they are as wide as their columns again. */
export class Goals {
  private rest = new Rest();

  goes(columns: Columns, rests: boolean) {
    this.rest.stops();
    for (const [column, room] of columns) {
      const was = Number.parseFloat(column?.style.getPropertyValue("--goal") ?? "") || 0;
      const goal = rests ? room : linesIn(room, was);
      if (goal !== was) column?.style.setProperty("--goal", `${goal}px`);
    }
    if (!rests) this.rest.after(() => this.goes(columns, true));
  }
}
