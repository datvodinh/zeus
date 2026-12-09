import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { iconPaths } from "../../icons.ts";
import { Cell } from "./Cell.tsx";

const cell = () => screen.getByTestId("c");

test("without onClick it is a plain row, not a button", () => {
  render(<Cell title="Version" value="1.2.0" testId="c" />);
  expect(cell().tagName).toBe("DIV");
  expect(screen.queryByRole("button")).toBeNull();
  expect(cell().querySelector("b")?.textContent).toBe("Version");
  expect(cell().querySelector(".val")?.textContent).toBe("1.2.0");
});

test("with onClick the whole row is one button that calls it", async () => {
  const onClick = vi.fn();
  render(<Cell title="Sign Out" onClick={onClick} testId="c" />);
  expect(cell().tagName).toBe("BUTTON");
  expect(cell().getAttribute("type")).toBe("button");
  await userEvent.click(screen.getByRole("button", { name: "Sign Out" }));
  expect(onClick).toHaveBeenCalledTimes(1);
});

test("the subtitle shows under the title only when given", () => {
  const { rerender } = render(<Cell title="Studio" testId="c" />);
  expect(cell().querySelector("small")).toBeNull();
  rerender(<Cell title="Studio" subtitle="Online" testId="c" />);
  expect(cell().querySelector("small")?.textContent).toBe("Online");
});

test("a value of zero or an empty string still draws the value slot; undefined does not", () => {
  const { rerender } = render(<Cell title="Runs" value={0} testId="c" />);
  expect(cell().querySelector(".val")?.textContent).toBe("0");
  rerender(<Cell title="Runs" value="" testId="c" />);
  expect(cell().querySelector(".val")).not.toBeNull();
  rerender(<Cell title="Runs" testId="c" />);
  expect(cell().querySelector(".val")).toBeNull();
});

test.each([
  [{}, ""],
  [{ mono: true }, "mono"],
  [{ destructive: true }, "red"],
  [{ mono: true, destructive: true }, "mono red"],
])("title flags %j draw the title as %j", (flags, cls) => {
  render(<Cell title="x" {...flags} testId="c" />);
  expect(cell().querySelector("b")?.className).toBe(cls);
});

test("no accessory by default; chevron draws the chevron", () => {
  const { rerender } = render(<Cell title="x" testId="c" />);
  expect(cell().querySelector("svg")).toBeNull();
  rerender(<Cell title="x" accessory="chevron" testId="c" />);
  expect(cell().querySelector("svg.chev path")?.getAttribute("d")).toBe(iconPaths.chevR);
});

test("the radio accessory is checked only when on", () => {
  const { rerender } = render(<Cell title="x" accessory="radio" testId="c" />);
  expect(cell().querySelector("span.radio")).not.toBeNull();
  rerender(<Cell title="x" accessory="radio" on testId="c" />);
  expect(cell().querySelector("svg.radio")).not.toBeNull();
});

test("the toggle accessory is a switch named by the title that reports the new state", async () => {
  const onToggle = vi.fn();
  const { rerender } = render(<Cell title="Dark Mode" accessory="toggle" onToggle={onToggle} />);
  const sw = screen.getByRole("switch", { name: "Dark Mode" });
  expect(sw.getAttribute("aria-checked")).toBe("false");
  await userEvent.click(sw);
  expect(onToggle).toHaveBeenLastCalledWith(true);
  rerender(<Cell title="Dark Mode" accessory="toggle" on onToggle={onToggle} />);
  expect(sw.getAttribute("aria-checked")).toBe("true");
  await userEvent.click(sw);
  expect(onToggle).toHaveBeenLastCalledWith(false);
});

test("a toggle under a title that is not text is named Toggle", () => {
  render(<Cell title={<i>Dark</i>} accessory="toggle" />);
  expect(screen.getByRole("switch", { name: "Toggle" })).toBeTruthy();
});

test("children sit between the value and the accessory", () => {
  render(
    <Cell title="x" value="v" accessory="chevron" testId="c">
      <em>extra</em>
    </Cell>,
  );
  expect([...cell().children].map((c) => c.tagName.toLowerCase())).toEqual(["span", "span", "em", "svg"]);
});
