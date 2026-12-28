import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { Bubbles } from "./bubbles.ts";

const timing = { duration: 500 };
const sized = (el: Element, high: number) =>
  Object.defineProperty(el, "offsetHeight", { value: high, configurable: true });

interface Run {
  of: Element;
  way: Record<string, string[]>;
  playState: string;
  cancel: () => void;
}
let runs: Run[] = [];

beforeEach(() => {
  runs = [];
  Element.prototype.animate = function (this: Element, way: unknown) {
    const run: Run = {
      of: this,
      way: way as Run["way"],
      playState: "running",
      cancel: vi.fn(() => void (run.playState = "idle")),
    };
    runs.push(run);
    return run as unknown as Animation;
  };
});
afterEach(() => {
  Reflect.deleteProperty(Element.prototype, "animate");
});

/** A row with what is said, its answer and a line under both. */
function row(...highs: number[]) {
  const el = document.createElement("div");
  el.innerHTML = '<div class="card says"></div><div class="me hangs"></div><div class="under"></div>';
  lay(el, ...highs);
  return el;
}

function lay(el: HTMLElement, ...highs: number[]) {
  for (const [i, part] of Array.from(el.children).entries()) sized(part, highs[i] ?? 0);
}

const from = (name: string) =>
  runs.flatMap(({ way }) => (way[name] ? [Number.parseFloat(way[name][0] ?? "")] : []));

test("bubbles go from the height they had, and their row has its new one at once", () => {
  const [bubbles, one] = [new Bubbles(), row(60, 38, 20)];
  bubbles.sees([one]);
  lay(one, 126, 60, 20);
  expect(bubbles.grows(one, timing)).toBe(true);
  expect(from("height")).toEqual([60, 38]);
  expect(from("marginBottom")).toEqual([126 - 60 + 60 - 38]);
  expect(runs.at(-1)?.of).toBe(one.lastElementChild);
});

test("a row whose bubbles have the same height, or that was not there before, stands still", () => {
  const [bubbles, one, other] = [new Bubbles(), row(60, 38, 20), row(80, 38, 20)];
  bubbles.sees([one]);
  lay(one, 60, 38, 42);
  expect([bubbles.grows(one, timing), bubbles.grows(other, timing)]).toEqual([false, false]);
  expect(runs).toEqual([]);
});

test("when lines break anew on the way, a bubble starts from where it got to", () => {
  const [bubbles, one] = [new Bubbles(), row(60, 38, 20)];
  bubbles.sees([one]);
  lay(one, 126, 38, 20);
  bubbles.grows(one, timing);
  lay(one, 90, 38, 20);
  bubbles.sees([one]);
  const first = runs;
  bubbles.stops();
  expect(first.map(({ playState }) => playState)).toEqual(["idle", "idle"]);
  runs = [];
  lay(one, 60, 38, 20);
  expect(bubbles.grows(one, timing)).toBe(true);
  expect([from("height"), from("marginBottom")]).toEqual([[90], [-30]]);
});
