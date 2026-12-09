import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { ActionHero } from "./ActionHero.tsx";

const parts = () => [...screen.getByTestId("action-hero").children].map((c) => [c.className, c.textContent]);

test("with everything given it reads label, amount, command, what, meta in that order", () => {
  render(
    <ActionHero label="Spend" amount="$40" command="terraform apply" what="Creates 2 servers" meta="prod" />,
  );
  expect(parts()).toEqual([
    ["lab", "Spend"],
    ["amt", "$40"],
    ["cmd mono", "terraform apply"],
    ["what", "Creates 2 servers"],
    ["meta", "prod"],
  ]);
});

test("amount, command and an empty what are left out; label and meta always show", () => {
  render(<ActionHero label="Run" what="" meta="" />);
  expect(parts()).toEqual([
    ["lab", "Run"],
    ["meta", ""],
  ]);
});
