import * as fc from "fast-check";
import { expect, test } from "vitest";
import { clampPane, PANE, TIGHT } from "./pane.ts";
import { clampSide, placeOf, SIDE, type Spot, STRIP, sideOf } from "./side.ts";

test("in every window with room for all, the list, the page and the pane keep their least widths, however they were dragged", () => {
  fc.assert(
    fc.property(
      fc.integer({ min: TIGHT, max: 4000 }),
      fc.integer({ min: 0, max: 4000 }),
      fc.integer({ min: 0, max: 4000 }),
      (win, list, pane) => {
        const side = clampSide(list, win, true);
        const beside = clampPane(pane, win, STRIP + side);
        expect(side).toBeGreaterThanOrEqual(SIDE.min);
        expect(side).toBeLessThanOrEqual(SIDE.max);
        expect(beside).toBeGreaterThanOrEqual(PANE.min);
        expect(win - STRIP - side - beside).toBeGreaterThanOrEqual(PANE.main);
      },
    ),
  );
});

test.each([
  ["/", "/"],
  ["/p/p1/threads", "/"],
  ["/t/t1", "/"],
  ["/archived", "/"],
  ["/inbox", "/inbox"],
  ["/inbox/q1", "/inbox"],
  ["/schedules/p1/s1", "/schedules"],
  ["/machines/agents/codex", "/machines"],
  ["/machinesque", "/"],
])("%s belongs to the icon of %s", (path, home) => expect(placeOf(path)).toBe(home));

test("only the projects and what waits have a list beside the icons, and only the projects hide or give way", () => {
  const spots = fc.constantFrom<Spot[]>("/", "/inbox", "/schedules", "/machines");
  const projects = fc.record({
    hidden: fc.boolean(),
    gives: fc.boolean(),
    slid: fc.boolean(),
    clear: fc.boolean(),
  });
  fc.assert(
    fc.property(spots, projects, (spot, p) => {
      const side = sideOf(spot, p);
      if (spot === "/inbox") return side === (p.clear ? "hidden" : undefined);
      if (spot !== "/") return side === "none";
      return side === (p.gives ? (p.slid ? "over" : "tucked") : p.hidden ? "hidden" : undefined);
    }),
  );
});
