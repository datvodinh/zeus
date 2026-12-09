import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { InboxRow } from "./InboxRow.tsx";

const base = {
  project: "Site",
  thread: "Fix login",
  action: "rm -rf build",
  consequence: "Deletes the build",
  age: "2m",
};
const row = () => screen.getByTestId("inbox-row");

test("the top line names project and thread, then the age", () => {
  render(<InboxRow {...base} />);
  expect([...(row().querySelector(".m")?.children ?? [])].map((c) => c.textContent)).toEqual([
    "Site · Fix login",
    "2m",
  ]);
});

test.each([
  ["Site", "", "Site"],
  ["", "Fix login", "Fix login"],
  ["", "", ""],
])("project %j and thread %j head the row as %j", (project, thread, want) => {
  render(<InboxRow {...base} project={project} thread={thread} />);
  expect(row().querySelector(".m span")?.textContent).toBe(want);
});

test("the action is monospaced only when asked", () => {
  const { rerender } = render(<InboxRow {...base} />);
  expect(row().querySelector(".a")?.className).toBe("a");
  rerender(<InboxRow {...base} actionMono />);
  expect(row().querySelector(".a")?.className).toBe("a mono");
});

test.each([
  ["ABCD-1234", "c mono"],
  ["WXYZ", "c mono"],
  ["AB1", "c"],
  ["Deletes the build", "c"],
  ["abcd-1234", "c"],
  ["ABCD 1234", "c"],
  ["", "c"],
])("a consequence of %j is drawn as %j: only a code is monospaced", (consequence, cls) => {
  render(<InboxRow {...base} consequence={consequence} />);
  expect(row().querySelector(".c")?.className).toBe(cls);
});

test("is a focusable button: click and Enter open it, other keys do not", async () => {
  const onClick = vi.fn();
  const user = userEvent.setup();
  render(<InboxRow {...base} onClick={onClick} />);
  expect(row().getAttribute("role")).toBe("button");
  await user.tab();
  expect(document.activeElement).toBe(row());
  await user.keyboard("{Enter}");
  await user.click(row());
  expect(onClick).toHaveBeenCalledTimes(2);
  fireEvent.keyDown(row(), { key: " " });
  fireEvent.keyDown(row(), { key: "Escape" });
  expect(onClick).toHaveBeenCalledTimes(2);
});

test("Enter on a row with no handler does nothing", () => {
  render(<InboxRow {...base} />);
  fireEvent.keyDown(row(), { key: "Enter" });
  expect(row()).toBeTruthy();
});

test("selected marks the row", () => {
  render(<InboxRow {...base} selected />);
  expect(row().className).toBe("irow on");
});

test("an open action replaces the age, and its click does not also open the row", async () => {
  const onClick = vi.fn();
  const open = vi.fn();
  render(<InboxRow {...base} onClick={onClick} open={{ label: "Open Sign-In", onClick: open }} />);
  expect(row().querySelector(".m")?.children).toHaveLength(1);
  await userEvent.click(screen.getByRole("button", { name: "Open Sign-In" }));
  expect(open).toHaveBeenCalledTimes(1);
  expect(onClick).not.toHaveBeenCalled();
});
