import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { iconPaths } from "../../icons.ts";
import { ThreadCard } from "./ThreadCard.tsx";

const card = () => screen.getByTestId("thread-card");
const face = () => card().querySelector(".face") as HTMLElement;

test.each([
  ["paused", iconPaths.pause],
  ["failed", iconPaths.warn],
  ["done", iconPaths.check],
  ["review_ready", iconPaths.check],
  ["needs_you", iconPaths.doc],
  ["something_new", iconPaths.doc],
])("a %s thread with no screen is faced with its icon", (state, path) => {
  render(<ThreadCard title="Fix login" state={state} latest="" />);
  expect(face().querySelector("path")?.getAttribute("d")).toBe(path);
});

test("a working thread with no screen shows the dots", () => {
  render(<ThreadCard title="Fix login" state="working" latest="" />);
  expect(screen.getByRole("img", { name: "Working" })).toBeTruthy();
});

test("a screen replaces the state's face", () => {
  render(<ThreadCard title="Fix login" state="working" latest="" screen={<img alt="screen" />} />);
  expect(screen.getByAltText("screen")).toBeTruthy();
  expect(screen.queryByRole("img", { name: "Working" })).toBeNull();
});

test("only a done thread has the dimmed face", () => {
  const { rerender } = render(<ThreadCard title="t" state="done" latest="" />);
  expect(face().className).toBe("face off");
  rerender(<ThreadCard title="t" state="review_ready" latest="" />);
  expect(face().className).toBe("face");
});

test.each([
  ["working", "Running the tests", "Running the tests"],
  ["needs_you", "", "Needs you"],
  ["review_ready", "", "Review ready"],
  ["archived", "", "archived"],
])("the line under a %s thread with latest %j reads %j", (state, latest, want) => {
  render(<ThreadCard title="t" state={state} latest={latest} />);
  expect(card().querySelector("small")?.textContent).toBe(want);
});

test("shows the title, marks selection and opens on click", async () => {
  const onClick = vi.fn();
  render(<ThreadCard title="Fix login" state="done" latest="" onClick={onClick} selected />);
  expect(card().querySelector("b")?.textContent).toBe("Fix login");
  expect(card().className).toBe("mcard sel");
  await userEvent.click(card());
  expect(onClick).toHaveBeenCalledTimes(1);
});
