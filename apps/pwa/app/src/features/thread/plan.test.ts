import { expect, test } from "vitest";
import { stateOf } from "../../components/thread/state.ts";
import { threadView, threadVm } from "../../test/vm.ts";
import { statusOf, stepOf, whereOf } from "./plan.ts";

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

const noon = new Date(2026, 2, 10, 12).getTime();
const nine = new Date(2026, 2, 10, 9, 5).getTime();
const run = { machineName: "Studio" } as never;

test.each([
  [{ active: true, latest: "Reading app.ts" }, [run], "Reading app.ts"],
  [{ active: true }, [run], "Working"],
  [{}, [], "Waiting for a machine"],
  [{ latest: "Second in line" }, [run], "Second in line"],
  [{ state: "needs_you", reason: "Sign in to Codex" }, [run], "Sign in to Codex"],
  [{ state: "needs_you" }, [run], "Needs you"],
  [{ state: "paused", reason: "Out of budget" }, [run], "Paused"],
  [{ state: "failed" }, [run], "Failed on Studio"],
  [{ state: "failed" }, [], "Failed"],
  [{ state: "review_ready" }, [run], "Ready for review"],
  [{ state: "done", updatedMs: nine }, [run], "Done at 9:05"],
] as [Parameters<typeof threadVm>[0], never[], string][])(
  "under the title of a phone's thread %o on %o reads %j",
  (over, runs, want) => {
    const thread = threadVm(over);
    expect(statusOf(threadView({ thread, runs }), stateOf(thread), noon)).toBe(want);
  },
);

test("with a plan, the line under the title is the step in hand", () => {
  const thread = threadVm({ active: true, latest: "Reading app.ts" });
  expect(statusOf(threadView({ thread, plan: plan("done", "now") }), "busy")).toBe("Step 1");
});
