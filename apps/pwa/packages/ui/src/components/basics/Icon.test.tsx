import { render } from "@testing-library/react";
import { expect, test } from "vitest";
import { iconPaths } from "../../icons.ts";
import { Icon } from "./Icon.tsx";

const svg = (c: HTMLElement) => c.querySelector("svg") as SVGSVGElement;

test("draws the named path on the 16 px grid, hidden from assistive technology", () => {
  const { container } = render(<Icon name="check" />);
  expect(svg(container).getAttribute("viewBox")).toBe("0 0 16 16");
  expect(svg(container).getAttribute("aria-hidden")).toBe("true");
  expect(svg(container).querySelector("path")?.getAttribute("d")).toBe(iconPaths.check);
  expect(svg(container).getAttribute("class")).toBe("i");
});

test("size and class name join the icon class", () => {
  const { container } = render(<Icon name="check" size="l" className="chev" />);
  expect(svg(container).getAttribute("class")).toBe("i l chev");
});

test("only the more icon is drawn with a heavier stroke", () => {
  expect(svg(render(<Icon name="more" />).container).style.strokeWidth).toBe("2.6");
  expect(svg(render(<Icon name="menu" />).container).getAttribute("style")).toBeNull();
});
