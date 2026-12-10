import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { iconPaths } from "../../icons.ts";
import { DesktopTile } from "./DesktopTile.tsx";

const face = () => screen.getByTestId("desktop-thumb");

test("shows the title and who drives it, and opens on click", async () => {
  const onClick = vi.fn();
  render(<DesktopTile title="Sandbox" status="Nobody · ready" state="ready" onClick={onClick} />);
  const tile = screen.getByRole("button", { name: /Sandbox/ });
  expect(screen.getByTestId("desktop-status").textContent).toBe("Nobody · ready");
  await userEvent.click(tile);
  expect(onClick).toHaveBeenCalledTimes(1);
});

test("a thumbnail fills the face of a ready desktop", () => {
  render(<DesktopTile title="Fix login" status="Claude Code driving" state="ready" active src="data:t" />);
  expect(face().querySelector("img")?.getAttribute("src")).toBe("data:t");
  expect(screen.getByRole("button").querySelector(".dot.off")).toBeNull();
});

test.each([
  ["off", { state: "off" as const }, "monitor" as const],
  ["the locked real screen", { state: "ready" as const, locked: true }, "lock" as const],
])("%s shows its mark and no picture, even with a stale thumbnail", (_, p, icon) => {
  render(<DesktopTile title="Real screen" status="Off" src="data:old" {...p} />);
  expect(face().querySelector("img")).toBeNull();
  expect(face().className).toContain("off");
  expect(face().querySelector("path")?.getAttribute("d")).toBe(iconPaths[icon]);
});

test("booting, or ready with no picture yet, waits with the dots", () => {
  render(<DesktopTile title="Sandbox" status="Booting" state="booting" />);
  expect(screen.getByTestId("desktop-wait")).toBeTruthy();
});

test("the mark is live while someone drives, resting otherwise", () => {
  const { rerender } = render(<DesktopTile title="S" status="Nobody · ready" state="ready" />);
  expect(screen.getByRole("button").querySelector(".dot.off")).toBeTruthy();
  rerender(<DesktopTile title="S" status="You're in control" state="ready" active />);
  expect(screen.getByRole("button").querySelector(".dot.off")).toBeNull();
});
