import { render } from "@testing-library/react";
import { expect, test } from "vitest";
import { iconPaths } from "../../icons.ts";
import { StatusMark } from "./StatusMark.tsx";

test.each([
  ["live", "dot live"],
  ["off", "dot off"],
  ["err", "dot err"],
  ["dot", "dot"],
] as const)("kind %s is a dot drawn as %j", (kind, cls) => {
  const { container } = render(<StatusMark kind={kind} />);
  expect(container.children).toHaveLength(1);
  expect(container.firstElementChild?.className).toBe(cls);
});

test("idle draws nothing, as the design system's status table says", () => {
  const { container } = render(<StatusMark kind="idle" />);
  expect(container.children).toHaveLength(0);
});

test("spinner is the small dots, never a spinner", () => {
  const { container } = render(<StatusMark kind="spinner" />);
  expect(container.firstElementChild?.className).toBe("dots sm");
  expect(container.firstElementChild?.getAttribute("aria-label")).toBe("Working");
});

test("check is the small check icon", () => {
  const { container } = render(<StatusMark kind="check" />);
  expect(container.querySelector("svg.i.s path")?.getAttribute("d")).toBe(iconPaths.check);
});
