import * as fc from "fast-check";
import { expect, test } from "vitest";
import { type Change, keeps, type Place, type Ride, rides } from "./rides.ts";

const GAP = 12;
const PAGE = 800;
const WAYS = [1, 0.7, 0.3, 0];

interface Row {
  id: number;
  high: number;
}

function laid(rows: Row[]): Map<number, Place> {
  let below = -GAP;
  const places = new Map<number, Place>();
  for (const { id, high } of rows.toReversed()) {
    below += high + GAP;
    places.set(id, { below, high });
  }
  return places;
}

const high = fc.oneof(fc.integer({ min: 20, max: 300 }), fc.integer({ min: 20, max: 3_000 }));
const some = fc.oneof({ weight: 3, arbitrary: fc.constant(null) }, { weight: 1, arbitrary: high });
const row = fc.record({ high, now: fc.option(high), before: some });
const changes = fc
  .tuple(fc.array(row, { minLength: 1, maxLength: 12 }), fc.array(high, { maxLength: 3 }))
  .map(([rows, last]) => ({
    was: rows.map(({ high }, id) => ({ id, high })),
    now: [
      ...rows.flatMap(({ high, now, before }, id) => [
        ...(before === null ? [] : [{ id: id + 100, high: before }]),
        ...(now === null ? [] : [{ id, high: now % 3 ? high : now }]),
      ]),
      ...last.map((high, i) => ({ id: i + 200, high })),
    ],
  }));

/** The rows from the top down as the page shows them, `left` of their way before them, measured from where the end was. */
function drawn(now: Map<number, Place>, rows: Map<number, Ride>, lift: number, left: number) {
  return Array.from(now, ([id, { below, high }]) => {
    const { from, to, top, low } = rows.get(id) ?? { from: 0, to: 0, top: 0 };
    const up = below + lift - to - (from - to) * left;
    const cut = low ? low[1] + (low[0] - low[1]) * left : 0;
    return { id, up, shows: up - top, ends: up - high, showsTo: up - high + Math.max(0, cut) };
  }).toReversed();
}

const change = (more: Partial<Change<number>> = {}): Change<number> => ({
  gap: GAP,
  lift: 0,
  page: PAGE,
  ...more,
});

// In a chat that fits on the page every new message, every one you deleted and Undo threw the others to their new place
// at once (1.30.0): the way was read from how far the page scrolls. What came lay over the line of what runs. Rule: every
// row starts where it stood, a new one comes right under the row above it and never shows over one that stood under it.
test("the rows of a chat at its end go as one page", () => {
  fc.assert(
    fc.property(changes, fc.integer({ min: -300, max: 300 }), ({ was, now }, lift) => {
      const [old, places] = [laid(was), laid(now)];
      const { rows } = rides(old, places, change({ lift }));
      fc.pre(rows.size > 0);
      for (const { id, up } of drawn(places, rows, lift, 1))
        if (old.has(id)) expect(up).toBeCloseTo(old.get(id)?.below ?? 0);
      for (const left of WAYS) {
        const page = drawn(places, rows, lift, left);
        for (const [i, under] of page.entries()) {
          const above = page[i - 1];
          if (!above) continue;
          if (!old.has(under.id)) expect(above.ends - under.shows).toBeCloseTo(GAP);
          else expect(above.showsTo - under.up).toBeGreaterThan(-0.01);
        }
      }
    }),
    { numRuns: 500 },
  );
});

test("when they land, nothing the page shows is away from its place or cut", () => {
  fc.assert(
    fc.property(changes, ({ was, now }) => {
      const places = laid(now);
      const { rows } = rides(laid(was), places, change());
      for (const [id, { below, high }] of places) {
        const { to, top, low } = rows.get(id) ?? { to: 0, top: 0 };
        if (to > 0) expect(below - high - to).toBeGreaterThanOrEqual(PAGE);
        if (top > 0) expect(below - to - top).toBeGreaterThanOrEqual(PAGE);
        if (low) expect(low[1]).toBeLessThanOrEqual(0);
      }
    }),
    { numRuns: 500 },
  );
});

test("one message moves the page by one page at most, however long it is, and only what the page lost leaps", () => {
  fc.assert(
    fc.property(
      fc.array(high, { minLength: 1, maxLength: 9 }),
      fc.array(high, { minLength: 1, maxLength: 5 }),
      (was, came) => {
        const old = laid(was.map((high, id) => ({ id, high })));
        const all = [...was, ...came].map((high, id) => ({ id, high }));
        const one = rides(old, laid(all.slice(0, was.length + 1)), change());
        expect(one.way).toBeLessThanOrEqual(PAGE + GAP);
        expect(one.rows.size).toBe(was.length + 1);
        const now = laid(all);
        const { way, rows } = rides(old, now, change());
        expect(rows.size > 0).toBe(way <= PAGE * 1.5);
        if (!rows.size)
          for (const id of old.keys())
            expect((now.get(id)?.below ?? 0) - (now.get(id)?.high ?? 0)).toBeGreaterThan(PAGE);
      },
    ),
    { numRuns: 500 },
  );
});

test("the first messages of a chat come from under its end", () => {
  const { rows } = rides(
    new Map(),
    laid([
      { id: 1, high: 40 },
      { id: 2, high: 60 },
    ]),
    change(),
  );
  expect(Array.from(rows.values(), ({ from }) => from)).toEqual([124, 124]);
});

test("away from its end, the row on top keeps its place and the others start where they stood", () => {
  fc.assert(
    fc.property(changes, fc.nat(), ({ was, now }, pick) => {
      const kept = now.filter(({ id }) => id < 100);
      fc.pre(kept.length > 0);
      const stands = (kept[pick % kept.length] as Row).id;
      const [old, places] = [laid(was), laid(now)];
      const { rows } = rides(old, places, change({ stands, page: 50_000 }));
      expect(rows.get(stands)).toMatchObject({ from: 0, to: 0, top: 0 });
      const under = (of: Map<number, Place>, id: number) =>
        (of.get(stands)?.below ?? 0) - (of.get(id)?.below ?? 0);
      for (const { id } of kept) expect(under(places, id) + (rows.get(id)?.from ?? 0)).toBe(under(old, id));
    }),
  );
});

// An answer that comes while your message is still on its way up: what comes hangs under it where it is by then.
test("what comes while the others are on their way does not show over a row that stood", () => {
  const all = [
    { id: 1, high: 90 },
    { id: 2, high: 300 },
    { id: 3, high: 40 },
  ];
  const rest = new Map([
    [1, 70],
    [2, 70],
    [3, 20],
  ]);
  const { rows } = rides(laid([all[0] as Row, all[2] as Row]), laid(all), change({ rest }));
  expect(rows.get(2)).toEqual({ from: 312, to: 0, top: 0, low: [312 + 70 - 20 - GAP, -GAP] });
});

// Rule: however many lines come or go in a chat, the row you read keeps its first line where it was, and one that began
// above the page the part of it in the middle.
test("the row you read keeps its height on the page", () => {
  const part = fc.integer({ min: -4_000, max: PAGE / 2 });
  const one = fc.integer({ min: 20, max: 5_000 });
  fc.assert(
    fc.property(part, one, fc.integer({ min: 0, max: 50_000 }), one, (top, before, now, after) => {
      fc.pre(top + before > PAGE / 2);
      const at = now - keeps({ top, high: before }, { top: now, high: after }, PAGE);
      if (top >= 0) expect(at).toBeCloseTo(top);
      else expect((PAGE / 2 - at) / after).toBeCloseTo((PAGE / 2 - top) / before);
    }),
    { numRuns: 500 },
  );
});
