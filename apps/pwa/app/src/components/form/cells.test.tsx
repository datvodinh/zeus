import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { Check } from "./Check.tsx";
import { Field } from "./Field.tsx";
import { Grp } from "./Grp.tsx";
import { MCell } from "./MCell.tsx";
import { Meter } from "./Meter.tsx";
import { PickCell } from "./PickCell.tsx";
import { Popup } from "./Popup.tsx";
import { SheetFoot } from "./SheetFoot.tsx";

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

test("Grp shows its head only when it has one", () => {
  render(
    <>
      <Grp head="Agents" testId="with">
        x
      </Grp>
      <Grp testId="without">y</Grp>
    </>,
  );
  expect(screen.getByTestId("with").querySelector(".mh")?.textContent).toBe("Agents");
  expect(screen.getByTestId("without").querySelector(".mh")).toBeNull();
});

test("Check draws the mark only when on", () => {
  const { container, rerender } = render(<Check on />);
  expect(container.querySelector("svg")).not.toBeNull();
  rerender(<Check on={false} />);
  expect(container.querySelector("svg")).toBeNull();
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

test("Popup shows the chosen option's label over a native select, and reports a change", async () => {
  const onChange = vi.fn();
  render(
    <Popup
      label="Env"
      value="prod"
      onChange={onChange}
      options={[
        { value: "dev", label: "Dev" },
        { value: "prod", label: "Production" },
        { value: "lab", label: "Lab", disabled: true },
      ]}
    />,
  );
  expect(document.querySelector(".popup > span")?.textContent).toBe("Production");
  const select = screen.getByLabelText<HTMLSelectElement>("Env");
  expect(select.options[2]?.disabled).toBe(true);
  await userEvent.selectOptions(select, "dev");
  expect(onChange).toHaveBeenCalledWith("dev");
});

test("Popup with a value that is no option shows the value itself", () => {
  render(<Popup label="Env" value="odd" onChange={() => {}} options={[{ value: "dev", label: "Dev" }]} />);
  expect(document.querySelector(".popup > span")?.textContent).toBe("odd");
});

test("SheetFoot: Cancel by default, the primary off while disabled or busy", async () => {
  const onBack = vi.fn();
  const onPrimary = vi.fn();
  const { rerender } = render(<SheetFoot onBack={onBack} primary="Save" onPrimary={onPrimary} />);
  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  expect(onBack).toHaveBeenCalledTimes(1);
  expect(onPrimary).toHaveBeenCalledTimes(1);
  rerender(
    <SheetFoot back="Back" onBack={onBack} primary="Save" onPrimary={onPrimary} busy left={<i>extra</i>} />,
  );
  expect(screen.getByRole("button", { name: "Back" })).toBeTruthy();
  expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(true);
  expect(screen.getByText("extra")).toBeTruthy();
  rerender(<SheetFoot onBack={onBack} primary="Save" onPrimary={onPrimary} disabled />);
  await userEvent.click(screen.getByTestId("sheet-primary"));
  expect(onPrimary).toHaveBeenCalledTimes(1);
});

test("MCell's sub is a second line under the label, so a long label keeps its width", () => {
  render(<MCell label="Fix the login page" sub="Billing web" value="Working" testId="c" />);
  const cell = screen.getByTestId("c");
  expect(cell.querySelector("small.l2")?.textContent).toBe("Billing web");
  expect(cell.querySelector(".v")?.textContent).toBe("Working");
  expect(cell.textContent).toBe("Fix the login pageBilling webWorking");
});
