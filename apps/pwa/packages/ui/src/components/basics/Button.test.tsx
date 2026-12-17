import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { Button } from "./Button.tsx";

test.each([
  ["primary", "regular", "mbtn pri"],
  ["destructive", "regular", "mbtn dest"],
  ["secondary", "large", "mbtn lg"],
  ["primary", "large", "mbtn pri lg"],
] as const)("variant %s at size %s draws as %s", (variant, size, cls) => {
  render(<Button label="Go" variant={variant} size={size} />);
  expect(screen.getByRole("button").className).toBe(cls);
});

test("a click calls onClick once", async () => {
  const onClick = vi.fn();
  render(<Button label="Go" onClick={onClick} />);
  await userEvent.click(screen.getByRole("button"));
  expect(onClick).toHaveBeenCalledTimes(1);
});
