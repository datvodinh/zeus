import { fireEvent, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { renderScreen } from "../../test/render.tsx";
import { threadView, threadVm } from "../../test/vm.ts";
import { PlanCapsule } from "./PlanCapsule.tsx";

const plan = [
  { text: "Read the code", state: "done", doneMs: 1 },
  { text: "Write the fix", state: "now", doneMs: 0 },
  { text: "Open the pull request", state: "todo", doneMs: 0 },
];

test("the capsule counts the plan's steps and drops them from under it; it stays and closes them", () => {
  const t = threadVm({ title: "Fix currency", state: "working", active: true });
  renderScreen(<PlanCapsule tv={threadView({ thread: t, plan })} />);
  const capsule = screen.getByTestId("thread-capsule");
  expect(screen.getByTestId("plan-count").textContent).toBe("2/3");
  const panel = screen.getByTestId("plan-panel");
  expect(panel.getAttribute("data-open")).toBe("false");
  expect(panel.hasAttribute("inert")).toBe(true);

  fireEvent.click(capsule);
  expect(panel.getAttribute("data-open")).toBe("true");
  expect(panel.hasAttribute("inert")).toBe(false);
  expect(capsule.getAttribute("aria-expanded")).toBe("true");
  expect(screen.getByTestId("title").textContent).toBe("Fix currency");
  expect([...panel.querySelectorAll(".ck")].map((r) => r.className)).toEqual(["ck d", "ck n", "ck"]);

  fireEvent.click(capsule);
  expect(panel.getAttribute("data-open")).toBe("false");
});

test("a click outside the plan and Escape close it; a click on a step does not", () => {
  const t = threadVm({ state: "working", active: true });
  renderScreen(<PlanCapsule tv={threadView({ thread: t, plan })} />);
  const panel = screen.getByTestId("plan-panel");
  fireEvent.click(screen.getByTestId("thread-capsule"));
  fireEvent.pointerDown(panel.querySelector(".ck") as Element);
  expect(panel.getAttribute("data-open")).toBe("true");
  fireEvent.pointerDown(document.body);
  expect(panel.getAttribute("data-open")).toBe("false");

  fireEvent.click(screen.getByTestId("thread-capsule"));
  fireEvent.keyDown(document, { key: "Escape" });
  expect(panel.getAttribute("data-open")).toBe("false");
});

test("a thread at rest has no step in hand, and its count is what was ticked off", () => {
  const t = threadVm({ state: "working", active: false, rested: true });
  renderScreen(<PlanCapsule tv={threadView({ thread: t, plan })} />);
  expect(screen.getByTestId("plan-count").textContent).toBe("1/3");
  expect(screen.getByTestId("plan-panel").querySelector(".ck.n")).toBeNull();
});

test("with no plan the capsule opens nothing", () => {
  renderScreen(<PlanCapsule tv={threadView({ thread: threadVm({ title: "Fix currency" }) })} />);
  const capsule = screen.getByTestId("thread-capsule");
  expect(capsule.tagName).toBe("SPAN");
  expect(screen.queryByTestId("plan-panel")).toBeNull();
});
