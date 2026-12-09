import { render } from "@testing-library/react";
import { expect, test } from "vitest";
import { iconPaths } from "../../icons.ts";
import { Radio } from "./Radio.tsx";

test("on draws the check, off an empty mark", () => {
  const on = render(<Radio on />).container;
  expect(on.querySelector("svg.radio path")?.getAttribute("d")).toBe(iconPaths.check);
  const off = render(<Radio on={false} />).container;
  expect(off.querySelector("svg")).toBeNull();
  expect(off.querySelector("span.radio")).not.toBeNull();
});
