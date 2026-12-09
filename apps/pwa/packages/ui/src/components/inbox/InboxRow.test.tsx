import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { InboxRow } from "./InboxRow.tsx";

const base = {
  avatar: <i data-testid="av" />,
  project: "Site",
  ask: "Push the branch",
  from: "Fix login",
  age: "2m",
};
const row = () => screen.getByTestId("inbox-row");

test("the row reads avatar, project and age, the ask, then where it comes from", () => {
  render(<InboxRow {...base} />);
  expect(row().querySelector(".iav")?.contains(screen.getByTestId("av"))).toBe(true);
  expect(row().querySelector(".m b")?.textContent).toBe("Site");
  expect(row().querySelector("[data-age]")?.textContent).toBe("2m");
  expect(row().querySelector(".a")?.textContent).toBe("Push the branch");
  expect(row().querySelector(".c")?.textContent).toBe("Fix login");
});

test("a command reads in mono, and no source line is drawn when there is none", () => {
  const { rerender } = render(<InboxRow {...base} fromMono />);
  expect(row().querySelector(".c")?.className).toBe("c mono");
  rerender(<InboxRow {...base} from="" />);
  expect(row().querySelector(".c")).toBeNull();
});

test("a tap or Enter opens the item; the open one is marked", async () => {
  const onClick = vi.fn();
  const { rerender } = render(<InboxRow {...base} onClick={onClick} />);
  await userEvent.click(row());
  row().focus();
  await userEvent.keyboard("{Enter}");
  expect(onClick).toHaveBeenCalledTimes(2);
  expect(row().className).toBe("irow");
  rerender(<InboxRow {...base} selected />);
  expect(row().className).toBe("irow on");
});
