import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { Button } from "./Button.tsx";

test("is a plain secondary button by default: type button, no variant class", () => {
  render(<Button label="Save" />);
  const b = screen.getByRole("button", { name: "Save" });
  expect(b.getAttribute("type")).toBe("button");
  expect(b.className).toBe("mbtn");
  expect(b.getAttribute("style")).toBeNull();
});

test.each([
  ["primary", "regular", "mbtn pri"],
  ["destructive", "regular", "mbtn dest"],
  ["secondary", "large", "mbtn lg"],
  ["primary", "large", "mbtn pri lg"],
] as const)("variant %s at size %s draws as %s", (variant, size, cls) => {
  render(<Button label="Go" variant={variant} size={size} />);
  expect(screen.getByRole("button").className).toBe(cls);
});

test("keeps the caller's class name and test id", () => {
  render(<Button label="Go" className="wide" testId="go" />);
  expect(screen.getByTestId("go").className).toBe("mbtn wide");
});

test("a click calls onClick once", async () => {
  const onClick = vi.fn();
  render(<Button label="Go" onClick={onClick} />);
  await userEvent.click(screen.getByRole("button"));
  expect(onClick).toHaveBeenCalledTimes(1);
});

test("a disabled button is dimmed and does not fire", async () => {
  const onClick = vi.fn();
  render(<Button label="Go" onClick={onClick} disabled />);
  const b = screen.getByRole<HTMLButtonElement>("button");
  expect(b.disabled).toBe(true);
  expect(b.style.opacity).toBe("0.4");
  await userEvent.click(b);
  expect(onClick).not.toHaveBeenCalled();
});

test("type submit submits the form it is in", () => {
  const onSubmit = vi.fn((e: { preventDefault: () => void }) => e.preventDefault());
  render(
    <form onSubmit={onSubmit}>
      <Button label="Send" type="submit" />
    </form>,
  );
  fireEvent.click(screen.getByRole("button"));
  expect(onSubmit).toHaveBeenCalledTimes(1);
});
