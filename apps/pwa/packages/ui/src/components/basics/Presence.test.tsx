import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { Presence } from "./Presence.tsx";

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
