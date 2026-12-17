import { render } from "@testing-library/react";
import { expect, test } from "vitest";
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

test("spinner is the small dots, never a spinner", () => {
  const { container } = render(<StatusMark kind="spinner" />);
  expect(container.firstElementChild?.className).toBe("dots sm");
  expect(container.firstElementChild?.getAttribute("aria-label")).toBe("Working");
});
