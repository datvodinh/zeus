import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { Section } from "./Section.tsx";

test("groups its rows under a heading and over a footer", () => {
  const { container } = render(
    <Section header="Account" footer="Signed in with GitHub">
      <span>row</span>
    </Section>,
  );
  expect(screen.getByRole("heading", { level: 2, name: "Account" })).toBeTruthy();
  expect(container.querySelector(".grp")?.textContent).toBe("row");
  expect(container.querySelector(".sf")?.textContent).toBe("Signed in with GitHub");
});

test("without header or footer only the group is drawn", () => {
  const { container } = render(<Section>row</Section>);
  expect(screen.queryByRole("heading")).toBeNull();
  expect(container.querySelector(".sf")).toBeNull();
  expect(container.querySelector("section")?.children).toHaveLength(1);
});
