import { render } from "@testing-library/react";
import { useRef } from "react";
import { afterEach, expect, test, vi } from "vitest";
import { moveTiming, useSlide } from "./slide.ts";

afterEach(() => {
  vi.restoreAllMocks();
  Reflect.deleteProperty(Element.prototype, "animate");
});

test("the Move motion is read as a length and a curve", () => {
  expect(moveTiming(" 0.3s cubic-bezier(0.2, 0.85, 0.25, 1)")).toEqual({
    duration: 300,
    easing: "cubic-bezier(0.2, 0.85, 0.25, 1)",
  });
  expect(moveTiming("300ms ease-out")).toEqual({ duration: 300, easing: "ease-out" });
  expect(moveTiming("")).toBeNull();
});

function Bar({ on }: { on: boolean }) {
  const bar = useRef<HTMLFormElement>(null);
  useSlide(bar, "writing", on);
  return (
    <form ref={bar} className={on ? "writing" : ""} style={{ ["--move" as string]: "0.3s ease" }}>
      <span data-testid="plus" />
      <button type="submit">Send</button>
    </form>
  );
}

/** A stand-in layout: one row at rest (44 tall), two while writing (84), where plus drops a row. */
function layout(tall: (bar: HTMLElement) => boolean) {
  vi.spyOn(HTMLElement.prototype, "offsetHeight", "get").mockImplementation(function (this: HTMLElement) {
    return tall(this) ? 84 : 44;
  });
  vi.spyOn(Element.prototype, "getBoundingClientRect").mockImplementation(function (this: Element) {
    const bar = this.parentElement as HTMLElement;
    const top = this.tagName === "SPAN" && tall(bar) ? 46 : 6;
    return { left: 8, top, width: 32, height: 32 } as DOMRect;
  });
}

test("the bar grows and its parts slide when the shape changes its height", () => {
  layout((bar) => bar.classList.contains("writing"));
  const moves: [Element, Keyframe[] | PropertyIndexedKeyframes | null][] = [];
  Element.prototype.animate = function (this: Element, frames) {
    moves.push([this, frames]);
    return { pause() {}, play() {} } as Animation;
  };
  const { rerender, container } = render(<Bar on={false} />);
  expect(moves).toEqual([]);
  rerender(<Bar on={true} />);
  const bar = container.querySelector("form") as HTMLFormElement;
  expect(bar.classList.contains("writing")).toBe(true);
  expect(moves).toEqual([
    [bar, { height: ["44px", "84px"] }],
    [bar.querySelector("span"), { transform: ["translate(0px, -40px)", "translate(0, 0)"] }],
  ]);
});

test("a bar whose height stays moves nothing", () => {
  layout(() => false);
  const animate = vi.fn();
  Element.prototype.animate = animate;
  const { rerender } = render(<Bar on={false} />);
  rerender(<Bar on={true} />);
  expect(animate).not.toHaveBeenCalled();
});
