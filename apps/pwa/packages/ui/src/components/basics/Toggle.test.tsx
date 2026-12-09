import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { Toggle } from "./Toggle.tsx";

test("is a switch named by its label whose checked state follows on", () => {
  const { rerender } = render(<Toggle on={false} label="Notifications" />);
  const t = screen.getByRole("switch", { name: "Notifications" });
  expect(t.getAttribute("aria-checked")).toBe("false");
  expect(t.className).toBe("tg");
  rerender(<Toggle on label="Notifications" />);
  expect(t.getAttribute("aria-checked")).toBe("true");
  expect(t.className).toBe("tg on");
});

test("a click asks for the opposite state and leaves the drawn state to its owner", async () => {
  const onChange = vi.fn();
  const { rerender } = render(<Toggle on={false} label="x" onChange={onChange} />);
  await userEvent.click(screen.getByRole("switch"));
  expect(onChange).toHaveBeenLastCalledWith(true);
  expect(screen.getByRole("switch").getAttribute("aria-checked")).toBe("false");
  rerender(<Toggle on label="x" onChange={onChange} />);
  await userEvent.click(screen.getByRole("switch"));
  expect(onChange).toHaveBeenLastCalledWith(false);
});

test("Space and Enter flip it from the keyboard", async () => {
  const onChange = vi.fn();
  const user = userEvent.setup();
  render(<Toggle on={false} label="x" onChange={onChange} />);
  await user.tab();
  await user.keyboard(" ");
  await user.keyboard("{Enter}");
  expect(onChange.mock.calls).toEqual([[true], [true]]);
});

test("disabled does not change, and a click without a handler does not throw", async () => {
  const onChange = vi.fn();
  render(
    <>
      <Toggle on label="locked" onChange={onChange} disabled />
      <Toggle on label="bare" />
    </>,
  );
  await userEvent.click(screen.getByRole("switch", { name: "locked" }));
  await userEvent.click(screen.getByRole("switch", { name: "bare" }));
  expect(onChange).not.toHaveBeenCalled();
});
