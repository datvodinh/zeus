import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { Dots, Presence } from "./Presence.tsx";

test("the dots are one image named Working, thinking by default, with three dots", () => {
  render(<Dots />);
  const d = screen.getByRole("img", { name: "Working" });
  expect(d.getAttribute("data-mode")).toBe("think");
  expect(d.className).toBe("dots");
  expect(d.querySelectorAll("i")).toHaveLength(3);
});

test("the dots take a mode, the small size and a test id", () => {
  render(<Dots mode="tool" small testId="d" />);
  const d = screen.getByTestId("d");
  expect(d.getAttribute("data-mode")).toBe("tool");
  expect(d.className).toBe("dots sm");
});

test.each(["think", "tool", "send", "wait", "ask", "offline"] as const)(
  "the presence bubble in mode %s is a status that carries the mode to its dots",
  (mode) => {
    render(<Presence mode={mode} />);
    const p = screen.getByRole("status");
    expect(p.getAttribute("data-mode")).toBe(mode);
    expect(screen.getByRole("img").getAttribute("data-mode")).toBe(mode);
    expect(p.querySelector(".plabel")).toBeNull();
  },
);

test("words join the dots only when a label is given", () => {
  render(<Presence mode="wait" label="Waiting for Studio" />);
  expect(screen.getByRole("status").textContent).toBe("Waiting for Studio");
});
