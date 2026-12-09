import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { Pill } from "./Pill.tsx";

test("shows its label, inverted only when asked", () => {
  render(
    <>
      <Pill label="dev" />
      <Pill label="prod" inverted />
    </>,
  );
  expect(screen.getByText("dev").className).toBe("pillx");
  expect(screen.getByText("prod").className).toBe("pillx inv");
});
