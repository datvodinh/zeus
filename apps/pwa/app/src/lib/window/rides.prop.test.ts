import * as fc from "fast-check";
import { expect, test } from "vitest";
import { type Change, onPage, type Place, type Read, type Ride, reads, rides, turns } from "./rides.ts";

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

const broken = fc.array(fc.record({ high, now: high }), { minLength: 1, maxLength: 12 }).map((rows) => ({
  was: laid(rows.map(({ high }, id) => ({ id, high }))),
  now: laid(rows.map(({ now }, id) => ({ id, high: now }))),
}));
const place = (places: Map<number, Place>, id: number) => places.get(id) as Place;

/** Where the line at this part of a row stands on a page that begins `up` over the end of the chat. */
const lineOf = (places: Map<number, Place>, id: number, up: number, part: number) =>
  up - place(places, id).below + part * place(places, id).high;

/** What you read on a page that begins `up` over the end of the chat. */
const readAt = (places: Map<number, Place>, up: number, last?: Read<number>) =>
  reads(
    Array.from(places, ([row, { below, high }]) => ({ row, top: up - below, high })),
    PAGE,
    last,
  );

/** How far over the end of the chat the page begins that has this line where you read it. */
function upFor(places: Map<number, Place>, { row, part, line }: Read<number>) {
  const { below, high } = place(places, row);
  return below - part * high + line;
}

// With the panel's width every long message broke its lines 5 to 11 times, and what you read ended 47 px lower (1.33.1).
// Rule: lines break once, the one you read stands still at every moment, and so does the last one at the end of a chat.
// All the others go with it as one page: the room between two messages is the same all the way.
test("when all lines break anew, the one you read stands still and the chat stays one page", () => {
  fc.assert(
    fc.property(broken, fc.option(fc.integer({ min: 0, max: 9_000 })), ({ was, now }, up) => {
      const read = up === null ? undefined : readAt(was, up);
      fc.pre(up === null || read !== undefined);
      const [from, to] = read ? [up ?? 0, upFor(now, read)] : [PAGE, PAGE];
      const rows = turns(was, now, 0, read);
      for (const left of WAYS) {
        let under: number | undefined;
        for (const [id, { high }] of now) {
          const one = rows.get(id) ?? { from: Number.NaN, part: Number.NaN };
          const drawn = high + (place(was, id).high - high) * left;
          const line = lineOf(now, id, to, one.part) + one.from * left;
          if (left === 1) expect(line).toBeCloseTo(lineOf(was, id, from, one.part));
          if (read ? id === read.row : id === was.size - 1) expect(line).toBeCloseTo(read?.line ?? PAGE);
          if (under !== undefined) expect(under - (line + (1 - one.part) * drawn)).toBeCloseTo(GAP);
          under = line - one.part * drawn;
        }
      }
    }),
    { numRuns: 500 },
  );
});

test("however often the panel comes and goes, the page ends where it began", () => {
  fc.assert(
    fc.property(broken, fc.integer({ min: 0, max: 9_000 }), fc.nat(4), ({ was, now }, up, times) => {
      let [at, last] = [up, readAt(was, up)];
      fc.pre(last !== undefined);
      for (let i = 0; i <= times * 2 + 1; i++) {
        last = readAt(i % 2 ? now : was, at, last) as Read<number>;
        at = upFor(i % 2 ? was : now, last);
      }
      expect(at).toBeCloseTo(up);
    }),
    { numRuns: 500 },
  );
});

test("you read the row in the middle of the page, by its first line if the page shows it", () => {
  const places = laid([
    { id: 1, high: 300 },
    { id: 2, high: 1_000 },
    { id: 3, high: 200 },
  ]);
  expect(readAt(places, 1_212)).toEqual({ row: 2, part: 0, line: 0 });
  expect(readAt(places, 1_112)).toEqual({ row: 2, part: 0.5, line: 400 });
  expect(readAt(places, 1_500)).toEqual({ row: 2, part: 0, line: 288 });
  expect(readAt(places, 1_650)).toEqual({ row: 1, part: 0, line: 126 });
  expect(readAt(places, 3_000)).toBeUndefined();
});

// All rows down to the end of a chat moved, and with 5,000 px under the page a step of an edge took 178 ms (1.37.0). Rule:
// whatever shows at some time of its way moves, and what is far from the page all the time does not.
test("when lines break anew, the rows you see on the way move, and those far from the page do not", () => {
  const far = fc.integer({ min: -3_000, max: 3_000 });
  fc.assert(
    fc.property(broken, fc.integer({ min: 0, max: 9_000 }), far, ({ now }, end, from) => {
      const rows = new Map(Array.from(now, ([id]) => [id, { from, part: 0 }]));
      const seen = onPage(rows, now, end, PAGE);
      for (const [id, { below, high }] of now) {
        const tops = [...WAYS, 0].map((left) => end - below + from * left);
        const shows = tops.some((top) => top < PAGE && top + high > 0);
        if (shows) expect(seen.has(id)).toBe(true);
        const [first, last] = [Math.min(...tops), Math.max(...tops) + high];
        if (first > 2 * PAGE || last < -PAGE) expect(seen.has(id)).toBe(false);
      }
    }),
    { numRuns: 500 },
  );
});
