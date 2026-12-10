import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { threadVm } from "../../test/vm.ts";
import { threadMenu } from "./threadMenu.tsx";

function peek(over: Parameters<typeof threadVm>[0]) {
  render(<>{threadMenu(new FakeClient().asClient(), "t1", threadVm(over)).peek}</>);
  return screen.getByTestId("thread-peek");
}

test.each([
  [
    "working through a plan",
    { state: "working" as const, planNow: 2, planTotal: 5 },
    "Working · step 2 of 5",
  ],
  ["working with no plan", { state: "working" as const }, "Working"],
  ["done after a plan", { state: "done" as const, planNow: 5, planTotal: 5 }, "Done"],
])("the peek of a thread %s says %j", (_, over, want) => {
  expect(peek(over).querySelector("span")?.textContent).toBe(want);
});

test("the peek names the thread and its latest words", () => {
  const p = peek({ title: "Fix login", state: "working", latest: "Ran tests" });
  expect(p.querySelector("b")?.textContent).toBe("Fix login");
  expect(p.querySelector("p")?.textContent).toBe("Ran tests");
});
