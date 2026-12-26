import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { arrowKeys, paneArrowKeys } from "./arrowKeys.ts";

function List() {
  return (
    // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- the list under test
    <div onKeyDown={arrowKeys}>
      <a href="/a">A</a>
      <button type="button" disabled>
        Off
      </button>
      <input aria-label="Find" />
      <button type="button">B</button>
    </div>
  );
}

test("Down and Up move the focus from row to row, past what is off, and stop at the ends", async () => {
  render(<List />);
  screen.getByText("A").focus();
  await userEvent.keyboard("{ArrowDown}");
  expect(document.activeElement).toBe(screen.getByText("B"));
  await userEvent.keyboard("{ArrowDown}");
  expect(document.activeElement).toBe(screen.getByText("B"));
  await userEvent.keyboard("{ArrowUp}{ArrowUp}");
  expect(document.activeElement).toBe(screen.getByText("A"));
});

test("a field in the list keeps its own arrows", async () => {
  render(<List />);
  screen.getByLabelText("Find").focus();
  await userEvent.keyboard("{ArrowDown}");
  expect(document.activeElement).toBe(screen.getByLabelText("Find"));
});

test("in the pane only the lists' rows take the arrows, not the bar's buttons", async () => {
  render(
    // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- the pane under test
    <div onKeyDown={paneArrowKeys}>
      <button type="button">Close</button>
      <button type="button" className="thread">
        One
      </button>
      <button type="button">Filter</button>
      <button type="button" className="frow">
        Two
      </button>
    </div>,
  );
  screen.getByText("Close").focus();
  await userEvent.keyboard("{ArrowDown}");
  expect(document.activeElement).toBe(screen.getByText("One"));
  await userEvent.keyboard("{ArrowDown}");
  expect(document.activeElement).toBe(screen.getByText("Two"));
  await userEvent.keyboard("{ArrowUp}");
  expect(document.activeElement).toBe(screen.getByText("One"));
});
