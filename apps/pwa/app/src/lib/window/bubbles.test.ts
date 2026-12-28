import * as fc from "fast-check";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { Bubbles } from "./bubbles.ts";

const timing = { duration: 500 };

interface Run {
  of: Element;
  way: Record<string, string[]>;
  adds: boolean;
  playState: string;
  cancel: () => void;
  effect: { getComputedTiming: () => { progress: number } };
}
let runs: Run[] = [];
let done = 0;

beforeEach(() => {
  runs = [];
  done = 0;
  Element.prototype.animate = function (this: Element, way: unknown, how: unknown) {
    const run: Run = {
      of: this,
      way: way as Run["way"],
      adds: (how as KeyframeAnimationOptions).composite === "add",
      playState: "running",
      cancel: vi.fn(() => void (run.playState = "idle")),
      effect: { getComputedTiming: () => ({ progress: done }) },
    };
    runs.push(run);
    return run as unknown as Animation;
  };
});
afterEach(() => {
  Reflect.deleteProperty(Element.prototype, "animate");
  document.body.replaceChildren();
});

const set = (el: Element, name: string, value: number) =>
  Object.defineProperty(el, name, { value, configurable: true });

/** A row with an answer, your own message and a line under both. */
function row(...highs: number[]) {
  const el = document.createElement("div");
  el.innerHTML =
    '<div class="card says"><p>Two agents.</p></div>' +
    '<div class="me" style="align-self: flex-end"><div>And tonight?</div></div><div class="under"></div>';
  for (const words of el.querySelectorAll(".says p, .me div")) set(words, "offsetHeight", 20);
  document.body.append(el);
  lay(el, ...highs);
  return el;
}

function lay(el: HTMLElement, ...highs: number[]) {
  for (const [i, part] of Array.from(el.children).entries()) set(part, "offsetHeight", highs[i] ?? 0);
}

const found = (el: Element, of: string) => el.querySelector(of) as HTMLElement;

/** What moves, and from where: each comes to rest where it is laid out. */
const from = (name: string) =>
  runs.flatMap(({ of, way }) =>
    way[name] ? [[of.className || of.localName, Number.parseFloat(way[name][0] ?? "")]] : [],
  );

/** Where a part of the row begins its way, all of its movements together. */
const starts = (el: Element, name: string) =>
  runs.reduce((sum, { of, way }) => sum + (of === el ? Number.parseFloat(way[name]?.[0] ?? "0") : 0), 0);

test("bubbles go from the height they had, their row has its new one at once, and no word moves in it", () => {
  const [bubbles, one] = [new Bubbles(), row(60, 38, 20)];
  bubbles.sees([one]);
  lay(one, 126, 60, 20);
  bubbles.turns([[one, { part: 1 }]], timing);
  expect(from("height")).toEqual([["card says", 60]]);
  expect(from("marginTop")).toEqual([
    ["p", -66],
    ["me", -11],
    ["card says", 66 + 22],
  ]);
  expect(from("marginBottom")).toEqual([["me", -11]]);
  expect(runs.filter(({ adds }) => adds).flatMap(({ way }) => Object.keys(way))).toEqual([
    "marginTop",
    "marginTop",
    "marginBottom",
    "marginTop",
  ]);
});

test("a row keeps its first line in place, or the part of it that you read", () => {
  const [bubbles, one] = [new Bubbles(), row(60, 38, 20)];
  bubbles.sees([one]);
  lay(one, 100, 38, 20);
  bubbles.turns([[one, { part: 0 }]], timing);
  expect([from("height"), from("marginTop"), from("marginBottom")]).toEqual([
    [["card says", 60]],
    [],
    [["under", 40]],
  ]);
  runs = [];
  lay(one, 60, 38, 20);
  bubbles.turns([[one, { part: 0.25 }]], timing);
  expect([from("height"), from("marginTop"), from("marginBottom")]).toEqual([
    [["card says", 100]],
    [
      ["p", 10],
      ["card says", -10],
    ],
    [["under", -30]],
  ]);
});

// Your message was cut on its way to other lines: over its words when it got one more, beside them when it lost one
// (1.33.3). Rule: it has its new size at once, and everything in its row starts from where it stood.
test("your own bubble is never cut, and its middle goes with its row, whatever part of that stays", () => {
  const high = fc.integer({ min: 20, max: 900 });
  const part = fc.double({ min: 0, max: 1, noNaN: true });
  fc.assert(
    fc.property(fc.tuple(high, high), fc.tuple(high, high), part, ([says, me], [saysNow, meNow], part) => {
      const [bubbles, one] = [new Bubbles(), row(says, me, 20)];
      bubbles.sees([one]);
      lay(one, saysNow, meNow, 20);
      runs = [];
      bubbles.turns([[one, { part }]], timing);
      const own = found(one, ".me");
      const ways = runs.filter(({ of }) => own.contains(of)).flatMap(({ way }) => Object.keys(way));
      expect(ways.filter((name) => !name.startsWith("margin"))).toEqual([]);
      let at = -part * (saysNow + meNow - says - me);
      const places = Array.from(one.children, (el) => {
        const [over, under] = [starts(el, "marginTop"), starts(el, "marginBottom")];
        const drawn = starts(el, "height") || (el as HTMLElement).offsetHeight;
        const middle = at + over + drawn / 2;
        at += over + drawn + under;
        return middle;
      });
      expect(places[0]).toBeCloseTo(says / 2);
      expect(places[1]).toBeCloseTo(says + me / 2);
      expect(places[2]).toBeCloseTo(says + me + 10);
    }),
  );
});

test("a row whose bubbles have the same size, or that was not there before, stands still", () => {
  const [bubbles, one, other] = [new Bubbles(), row(60, 38, 20), row(80, 38, 20)];
  bubbles.sees([one]);
  lay(one, 60, 38, 42);
  bubbles.turns(
    [
      [one, { part: 1 }],
      [other, { part: 1 }],
    ],
    timing,
  );
  expect(runs).toEqual([]);
});

test("when lines break anew on the way, a bubble starts from where it got to", () => {
  const [bubbles, one] = [new Bubbles(), row(60, 38, 20)];
  bubbles.sees([one]);
  lay(one, 126, 38, 20);
  bubbles.turns([[one, { part: 0 }]], timing);
  lay(one, 90, 38, 20);
  bubbles.sees([one]);
  const first = runs;
  bubbles.stops();
  expect(first.map(({ playState }) => playState)).toEqual(["idle", "idle"]);
  runs = [];
  lay(one, 60, 38, 20);
  bubbles.turns([[one, { part: 0 }]], timing);
  expect([from("height"), from("marginBottom")]).toEqual([[["card says", 90]], [["under", -30]]]);
});

test("your own bubble too, which has the size of its new lines all the way", () => {
  const [bubbles, one] = [new Bubbles(), row(60, 40, 20)];
  bubbles.sees([one]);
  lay(one, 60, 80, 20);
  bubbles.turns([[one, { part: 1 }]], timing);
  done = 0.75;
  bubbles.sees([one]);
  bubbles.stops();
  runs = [];
  lay(one, 60, 40, 20);
  bubbles.turns([[one, { part: 1 }]], timing);
  expect(from("marginBottom")).toEqual([["me", 15]]);
});
