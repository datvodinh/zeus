import { render } from "@testing-library/react";
import { expect, test } from "vitest";
import { LeaseBar } from "./LeaseBar.tsx";

test.each([
  [0, "0%"],
  [0.25, "25%"],
  [1, "100%"],
  [1.7, "100%"],
  [-0.3, "0%"],
])("remaining %d fills the bar to %s", (remaining, width) => {
  const { container } = render(<LeaseBar remaining={remaining} label="45 min left" />);
  expect((container.querySelector(".pbar i") as HTMLElement).style.width).toBe(width);
  expect(container.querySelector("span")?.textContent).toBe("45 min left");
});
