import { fireEvent, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { defaultStep, setTextSize } from "../../lib/textSize.ts";
import { renderScreen } from "../../test/render.tsx";
import { TextSize } from "./TextSize.tsx";

afterEach(() => setTextSize(defaultStep));

test("a slider of five steps on the default, and a step applies live", () => {
  renderScreen(<TextSize />);
  const s = screen.getByTestId<HTMLInputElement>("text-size");
  expect([s.min, s.max, s.value]).toEqual(["0", "4", "1"]);
  expect(s.getAttribute("aria-valuetext")).toBe("2 of 5");
  fireEvent.change(s, { target: { value: "4" } });
  expect(document.documentElement.style.zoom).toBe("1.47");
  expect(s.getAttribute("aria-valuetext")).toBe("5 of 5");
});
