import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { GlassButton } from "./GlassButton.tsx";

test("prominent adds the prominent look", () => {
  render(<GlassButton icon="plus" label="New" prominent />);
  expect(screen.getByRole("button").className).toBe("gbtn glass prom");
});
