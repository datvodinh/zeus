import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { Segmented } from "./Segmented.tsx";

const options = ["Day", "Week", "Month"];

test("is a named tab list with one tab an option and only the selected one marked", () => {
  render(<Segmented options={options} selected={1} onSelect={() => {}} label="Range" />);
  expect(screen.getByRole("tablist", { name: "Range" })).toBeTruthy();
  const tabs = screen.getAllByRole("tab");
  expect(tabs.map((t) => t.textContent)).toEqual(options);
  expect(tabs.map((t) => t.getAttribute("aria-selected"))).toEqual(["false", "true", "false"]);
  expect(tabs.map((t) => t.className)).toEqual(["", "on", ""]);
});

test("a selection out of range marks no tab", () => {
  render(<Segmented options={options} selected={9} onSelect={() => {}} />);
  expect(screen.queryByRole("tab", { selected: true })).toBeNull();
});

test("a click selects that option by index, the selected one included", async () => {
  const onSelect = vi.fn();
  render(<Segmented options={options} selected={0} onSelect={onSelect} />);
  await userEvent.click(screen.getByRole("tab", { name: "Month" }));
  await userEvent.click(screen.getByRole("tab", { name: "Day" }));
  expect(onSelect.mock.calls).toEqual([[2], [0]]);
});

test("every tab is reachable with Tab, and Enter or Space selects it", async () => {
  const onSelect = vi.fn();
  const user = userEvent.setup();
  render(<Segmented options={options} selected={0} onSelect={onSelect} />);
  await user.tab();
  await user.tab();
  expect(document.activeElement?.textContent).toBe("Week");
  await user.keyboard("{Enter}");
  await user.keyboard(" ");
  expect(onSelect.mock.calls).toEqual([[1], [1]]);
});

test("other keys select nothing", () => {
  const onSelect = vi.fn();
  render(<Segmented options={options} selected={0} onSelect={onSelect} />);
  for (const key of ["ArrowRight", "Escape", "a", "Tab"])
    fireEvent.keyDown(screen.getByRole("tab", { name: "Week" }), { key });
  expect(onSelect).not.toHaveBeenCalled();
});
