import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { Field } from "./Field.tsx";
import { MCell } from "./MCell.tsx";
import { Meter } from "./Meter.tsx";
import { PickCell } from "./PickCell.tsx";

test("MCell with onClick is a button; without, plain text; right replaces the value", async () => {
  const onClick = vi.fn();
  render(
    <>
      <MCell label="Open" value="3" onClick={onClick} testId="a" />
      <MCell label="Plain" value={0} testId="b" />
      <MCell label="Custom" value="hidden" right={<i>right</i>} testId="c" mono />
      <MCell label="Bare" testId="d" />
    </>,
  );
  expect(screen.getByTestId("a").tagName).toBe("BUTTON");
  await userEvent.click(screen.getByTestId("a"));
  expect(onClick).toHaveBeenCalledTimes(1);
  expect(screen.getByTestId("b").tagName).toBe("DIV");
  expect(screen.getByTestId("b").textContent).toBe("Plain0");
  expect(screen.getByTestId("c").textContent).toBe("Customright");
  expect(screen.getByTestId("c").querySelector(".mono")?.textContent).toBe("Custom");
  expect(screen.getByTestId("d").querySelector(".v")).toBeNull();
});

test("Field labels the control inside it", () => {
  render(
    <Field label="Name">
      <input />
    </Field>,
  );
  expect(screen.getByLabelText("Name:")).toBeTruthy();
});

test("PickCell is a radio that says whether it is chosen and reports a pick", async () => {
  const onPick = vi.fn();
  const { rerender } = render(<PickCell label="Codex" on={false} onPick={onPick} />);
  const radio = screen.getByRole("radio", { name: "Codex" });
  expect(radio.getAttribute("aria-checked")).toBe("false");
  await userEvent.click(radio);
  expect(onPick).toHaveBeenCalledTimes(1);
  rerender(<PickCell label="Codex" on onPick={onPick} />);
  expect(radio.getAttribute("aria-checked")).toBe("true");
});

test.each([
  [-5, "0%"],
  [0, "0%"],
  [42.5, "42.5%"],
  [100, "100%"],
  [250, "100%"],
])("Meter at %s fills %s of the bar", (pct, width) => {
  render(<Meter label="5-hour limit" value="x" pct={pct} />);
  expect(screen.getByTestId("meter").querySelector<HTMLElement>(".pbar i")?.style.width).toBe(width);
  expect(screen.getByTestId("meter").textContent).toBe("5-hour limitx");
});

test("MCell's sub is a second line under the label, so a long label keeps its width", () => {
  render(<MCell label="Fix the login page" sub="Billing web" value="Working" testId="c" />);
  const cell = screen.getByTestId("c");
  expect(cell.querySelector("small.l2")?.textContent).toBe("Billing web");
  expect(cell.querySelector(".v")?.textContent).toBe("Working");
  expect(cell.textContent).toBe("Fix the login pageBilling webWorking");
});
