import { expect, test } from "vitest";
import { threadView, threadVm } from "../../test/vm.ts";
import { stepOf, whereOf } from "./plan.ts";

const plan = (...states: string[]) => states.map((state, i) => ({ text: `Step ${i}`, state, doneMs: 0 }));
const at = (states: string[], over = {}) => {
  const s = stepOf({ plan: plan(...states), thread: threadVm(over) });
  return s && `${s.at}/${s.of}`;
};

test.each([
  [["done", "now", "todo"], "2/3"],
  [["done", "in_progress", "todo"], "2/3"],
  [["done", "failed", "todo"], "2/3"],
  [["done", "todo", "todo"], "2/3"],
  [["done", "done"], "2/2"],
  [["todo", "todo"], "1/2"],
])("with steps %j it stands at %s", (states, want) => {
  expect(at(states)).toBe(want);
});

test("the plan's numbers stand in until its steps are loaded, and a finished thread has no step", () => {
  expect(at([], { planNow: 0, planTotal: 4 })).toBe("1/4");
  expect(at([], { planNow: 3, planTotal: 4 })).toBe("3/4");
  expect(at([])).toBeNull();
  expect(at(["done", "now"], { state: "done" })).toBeNull();
});

test("a paused thread says so, whatever its step", () => {
  expect(whereOf(threadView({ thread: threadVm({ state: "paused" }), plan: plan("now") }))).toBe("Paused");
  expect(whereOf(threadView())).toBe("");
});
