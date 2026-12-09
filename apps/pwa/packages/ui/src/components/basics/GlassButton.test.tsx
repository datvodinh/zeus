import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { iconPaths } from "../../icons.ts";
import { GlassButton } from "./GlassButton.tsx";

test("is named by its label, draws its icon and calls onClick", async () => {
  const onClick = vi.fn();
  render(<GlassButton icon="plus" label="New Thread" onClick={onClick} />);
  const b = screen.getByRole("button", { name: "New Thread" });
  expect(b.querySelector("path")?.getAttribute("d")).toBe(iconPaths.plus);
  expect(b.className).toBe("gbtn glass");
  await userEvent.click(b);
  expect(onClick).toHaveBeenCalledTimes(1);
});

test("prominent adds the prominent look", () => {
  render(<GlassButton icon="plus" label="New" prominent />);
  expect(screen.getByRole("button").className).toBe("gbtn glass prom");
});
