import * as fc from "fast-check";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { Goals, linesIn, OVER, SPARE } from "./goals.ts";

test("lines break when they no longer fit or have much room beside them", () => {
  const seen: number[] = [];
  let lines = 0;
  for (const room of [700, 760, 827, 692, 691, 619, 618, 681, 682]) seen.push((lines = linesIn(room, lines)));
  expect(seen).toEqual([700, 700, 700, 700, 627, 627, 554, 554, 618]);
});

// While the panel opened, a long message broke its lines anew in up to 11 pictures, and while an edge was dragged in half
// of them (1.33.1). Rule: however an edge goes, no line is cut off, and between two breaks it goes a good way.
test("however an edge is dragged, lines fit and seldom break", () => {
  const steps = fc.array(fc.integer({ min: -120, max: 120 }), { maxLength: 200 });
  fc.assert(
    fc.property(fc.integer({ min: 300, max: 1_000 }), steps, (from, by) => {
      let [room, lines, breaks, way] = [from, from, 0, 0];
      for (const step of by) {
        const next = Math.max(1, room + step);
        way += Math.abs(next - room);
        room = next;
        const now = linesIn(room, lines);
        if (now !== lines) breaks += 1;
        lines = now;
        expect(lines).toBeLessThanOrEqual(room + OVER);
        expect(room - lines).toBeLessThan(2 * SPARE);
        expect((breaks - 1) * SPARE).toBeLessThanOrEqual(way);
      }
    }),
    { numRuns: 500 },
  );
});

beforeEach(() => void vi.useFakeTimers());
afterEach(() => void vi.useRealTimers());

test("an edge that rests or that you let go of gives the lines all of their column", () => {
  const goals = new Goals();
  const column = document.createElement("div");
  const goal = () => column.style.getPropertyValue("--goal");
  column.style.setProperty("--goal", "700px");
  goals.goes([[column, 696]], false);
  expect(goal()).toBe("700px");
  goals.goes([[column, 650]], false);
  expect(goal()).toBe("586px");
  vi.advanceTimersByTime(149);
  goals.goes([[column, 640]], false);
  vi.advanceTimersByTime(149);
  expect(goal()).toBe("586px");
  vi.advanceTimersByTime(1);
  vi.advanceTimersToNextFrame();
  expect(goal()).toBe("640px");
  goals.goes([[column, 500]], false);
  goals.goes([[column, 700]], true);
  expect(goal()).toBe("700px");
  vi.runAllTimers();
  expect(goal()).toBe("700px");
});

// A picture that took longer than an edge has to rest was taken for a rest: the lines had all their room for a moment, at
// up to 22 of 156 steps, and that made the next picture take longer still (1.37.0).
test("an edge whose next step waits behind a slow picture does not rest", () => {
  const goals = new Goals();
  const column = document.createElement("div");
  const goal = () => column.style.getPropertyValue("--goal");
  column.style.setProperty("--goal", "700px");
  goals.goes([[column, 650]], false);
  vi.advanceTimersByTime(150);
  goals.goes([[column, 640]], false);
  vi.advanceTimersToNextFrame();
  expect(goal()).toBe("586px");
});
