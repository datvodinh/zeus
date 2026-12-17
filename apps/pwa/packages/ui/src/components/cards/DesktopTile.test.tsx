import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { iconPaths } from "../../icons.ts";
import { DesktopTile } from "./DesktopTile.tsx";

const face = () => screen.getByTestId("desktop-thumb");

test.each([
  ["off", { state: "off" as const }, "monitor" as const],
  ["the locked real screen", { state: "ready" as const, locked: true }, "lock" as const],
])("%s shows its mark and no picture, even with a stale thumbnail", (_, p, icon) => {
  render(<DesktopTile title="Real screen" status="Off" src="data:old" {...p} />);
  expect(face().querySelector("img")).toBeNull();
  expect(face().className).toContain("off");
  expect(face().querySelector("path")?.getAttribute("d")).toBe(iconPaths[icon]);
});
