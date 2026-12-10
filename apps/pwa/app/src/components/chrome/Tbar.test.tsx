import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { renderScreen } from "../../test/render.tsx";
import { Tbar } from "./Tbar.tsx";

const bar = (
  <Tbar
    title="Threads"
    sub="Site"
    left={<button type="button">L</button>}
    right={<button type="button">R</button>}
  />
);

test("on a phone: the title centered with its sub line, and both sides", () => {
  renderScreen(bar);
  expect(screen.getByTestId("title").textContent).toBe("Threads");
  expect(screen.getByTestId("title").className).toBe("t-hl");
  expect(document.querySelector(".ttl small")?.textContent).toBe("Site");
  expect(screen.getByRole("button", { name: "L" })).toBeTruthy();
  expect(screen.getByRole("button", { name: "R" })).toBeTruthy();
});

test.each([
  ["main", "tbar"],
  ["pane", "tbar ptbar"],
] as const)("wide, in the %s: the toolbar line", (place, cls) => {
  renderScreen(bar, { wide: true, place });
  expect(document.querySelector(".tbar")?.className).toBe(cls);
  expect(screen.getByTestId("title").textContent).toBe("Threads");
  expect(document.querySelector(".tt small")?.textContent).toBe("Site");
});

test("wide and embedded: no bar at all", () => {
  renderScreen(bar, { wide: true, place: "embedded" });
  expect(screen.queryByTestId("title")).toBeNull();
  expect(screen.queryByRole("button")).toBeNull();
});

test("embedded on a phone (a tab of the phone's Overview) has no bar either", () => {
  renderScreen(bar, { place: "embedded" });
  expect(screen.queryByTestId("title")).toBeNull();
});
