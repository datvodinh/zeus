import { fireEvent, render } from "@testing-library/react";
import { expect, test } from "vitest";
import { FileIcon, fileGlyph } from "./FileIcon.tsx";

test("a name picks code, a picture or a page", () => {
  expect(fileGlyph("refunds.csv")).toBe("code");
  expect(fileGlyph("main.GO")).toBe("code");
  expect(fileGlyph("shot.png")).toBe("image");
  expect(fileGlyph("plan.md")).toBe("doc");
  expect(fileGlyph("Makefile")).toBe("doc");
  expect(fileGlyph(".env")).toBe("doc");
});

test("draws the glyph, or the thumbnail when there is one", () => {
  const { container, rerender } = render(<FileIcon glyph="folder" />);
  expect(container.querySelector(".ficon svg")).not.toBeNull();
  expect(container.querySelector("img")).toBeNull();
  rerender(<FileIcon glyph="image" src="/thumb?path=a.png" side={62} />);
  const img = container.querySelector("img");
  expect(img?.getAttribute("src")).toBe("/thumb?path=a.png");
  expect((container.firstChild as HTMLElement).style.width).toBe("62px");
});

test("a thumbnail that fails to load falls back to the glyph", () => {
  const { container } = render(<FileIcon glyph="image" src="/thumb?path=gone.png" />);
  fireEvent.error(container.querySelector("img") as HTMLImageElement);
  expect(container.querySelector("img")).toBeNull();
  expect(container.querySelector("svg")).not.toBeNull();
});
