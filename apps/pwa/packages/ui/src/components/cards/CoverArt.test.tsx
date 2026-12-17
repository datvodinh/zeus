import { render } from "@testing-library/react";
import { expect, test } from "vitest";
import { artHash, artShapes, CoverArt } from "./CoverArt.tsx";

test("one light accent in each composition (the dot field lights four dots), the rest in the four grays", () => {
  for (let i = 0; i < 60; i++) {
    const seed = `seed-${i}`;
    const s = artShapes(seed);
    expect(s.filter((x) => x.tone < 0)).toHaveLength(artHash(seed) % 6 === 3 ? 4 : 1);
    expect(s.every((x) => x.tone >= -1 && x.tone <= 3)).toBe(true);
  }
});

test("draws the shapes in a box that fills its place, hidden from assistive tech", () => {
  const { container } = render(<CoverArt seed="studio" />);
  const svg = container.querySelector("svg");
  expect(svg?.getAttribute("viewBox")).toBe("0 0 175 132");
  expect(svg?.getAttribute("preserveAspectRatio")).toBe("xMidYMid slice");
  expect(svg?.getAttribute("aria-hidden")).toBe("true");
  expect(container.querySelectorAll("path")).toHaveLength(artShapes("studio").length);
});
