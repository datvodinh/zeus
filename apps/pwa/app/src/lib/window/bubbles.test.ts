import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { Bubbles } from "./bubbles.ts";

const timing = { duration: 500 };

interface Run {
  of: Element;
  way: Record<string, string[]>;
  adds: boolean;
  playState: string;
  cancel: () => void;
}
let runs: Run[] = [];

beforeEach(() => {
  runs = [];
  Element.prototype.animate = function (this: Element, way: unknown, how: unknown) {
    const run: Run = {
      of: this,
      way: way as Run["way"],
      adds: (how as KeyframeAnimationOptions).composite === "add",
      playState: "running",
      cancel: vi.fn(() => void (run.playState = "idle")),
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

test("bubbles go from the height they had, their row has its new one at once, and no word moves in it", () => {
  const [bubbles, one] = [new Bubbles(), row(60, 38, 20)];
  bubbles.sees([one]);
  lay(one, 126, 60, 20);
  bubbles.turns([[one, { part: 1 }]], timing);
  expect(from("height")).toEqual([
    ["card says", 60],
    ["me", 38],
  ]);
  expect(from("marginTop")).toEqual([
    ["p", -66],
    ["div", -22],
    ["card says", 66 + 22],
  ]);
  expect(from("marginBottom")).toEqual([]);
  expect(runs.filter(({ adds }) => adds).flatMap(({ way }) => Object.keys(way))).toEqual(
    Array(3).fill("marginTop"),
  );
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

test("your own bubble gets its new width on the way too, and its words keep the lines they have", () => {
  const [bubbles, one] = [new Bubbles(), row(60, 38, 20)];
  const [own, words] = [found(one, ".me"), found(one, ".me div")];
  set(own, "offsetWidth", 420);
  bubbles.sees([one]);
  set(own, "offsetWidth", 300);
  set(words, "offsetWidth", 270);
  bubbles.turns([[one, { part: 1 }]], timing);
  expect(runs.map(({ of, way }) => [of, way.width])).toEqual([
    [own, ["420px", "300px"]],
    [words, ["270px", "270px"]],
  ]);
  expect(runs[0]?.way.maxWidth).toEqual(["none", "none"]);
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
