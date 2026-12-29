import { act, fireEvent, screen } from "@testing-library/react";
import { Profiler } from "react";
import { beforeEach, expect, test, vi } from "vitest";
import { usePath } from "../../../lib/router.ts";
import { project, renderScreen } from "../../../test/render.tsx";
import { settingsClient } from "../../../test/settingsKit.ts";
import { MacShell } from "../MacShell.tsx";

const none = () => {};
const AtPath = () => <MacShell path={usePath()} onNewProject={none} />;

/** A project's chat with its threads beside it. */
function show() {
  history.replaceState(null, "", "/p/p1/threads");
  const rendered = vi.fn();
  renderScreen(
    <Profiler id="window" onRender={rendered}>
      <AtPath />
    </Profiler>,
    { client: settingsClient(), wide: true, projects: [project({ id: "p1", name: "Site" })] },
  );
  return rendered;
}

const win = () => screen.getByTestId("mac-window");
const width = (name: string) => win().style.getPropertyValue(name);
const goals = () => ["main", "pane"].map((id) => screen.getByTestId(id).style.getPropertyValue("--goal"));
const sized = (to: number) => {
  window.innerWidth = to;
  fireEvent(window, new Event("resize"));
};
const columns = [
  ["sidebar", "--side-w"],
  ["side-edge", "--side-w"],
  ["main", "--side-w"],
  ["main", "--pane-w"],
  ["pane", "--pane-w"],
  ["pane-edge", "--pane-w"],
] as const;
const own = () => columns.map(([id, name]) => screen.getByTestId(id).style.getPropertyValue(name));
const all = () => columns.map(([, name]) => width(name));

beforeEach(() => {
  sessionStorage.clear();
  Element.prototype.setPointerCapture = none;
  window.innerWidth = 1440;
});

// Each step of the browser's edge rendered both pages, and their lines broke anew at up to 139 of 240 steps (1.37.0).
test("a step of the window's own edge renders nothing and breaks no line that still fits, and a rest gives lines all their room", () => {
  const rendered = show();
  vi.useFakeTimers();
  try {
    rendered.mockClear();
    const step = (to: number) => {
      sized(to);
      return goals();
    };
    expect(step(1434)).toEqual(["714px", "414px"]);
    expect(step(1400)).toEqual(["610px", "414px"]);
    expect(step(1340)).toEqual(["610px", "414px"]);
    expect(rendered).not.toHaveBeenCalled();
    act(() => void vi.advanceTimersByTime(200));
    expect(goals()).toEqual(["614px", "414px"]);
    expect(rendered).toHaveBeenCalled();
  } finally {
    vi.useRealTimers();
  }
});

test("a window that gets too narrow for all its columns puts the projects away in the same step, with every width right", () => {
  localStorage.setItem("paneWidth", "480");
  window.innerWidth = 1300;
  show();
  const seen = [1100, 1030, 1300].map((to) => {
    act(() => sized(to));
    return [win().dataset.side, width("--pane-w"), goals()[0]];
  });
  expect(seen).toEqual([
    [undefined, "388px", "336px"],
    ["tucked", "480px", "498px"],
    [undefined, "480px", "508px"],
  ]);
});

// Safari gives no element a new value for the `inherit` of a width that is registered as not inherited.
test("every column has its own widths from its first picture on, and at each step of an edge", () => {
  show();
  expect(own()).toEqual(["260px", "260px", "260px", "414px", "414px", "414px"]);
  const edge = screen.getByTestId("side-edge");
  fireEvent.pointerDown(edge, { clientX: 312, pointerId: 1 });
  fireEvent.pointerMove(edge, { clientX: 332, pointerId: 1 });
  expect(own()[0]).toBe("280px");
  expect(own()).toEqual(all());
  fireEvent.pointerUp(edge, { clientX: 332, pointerId: 1 });
  expect(own()).toEqual(all());
});
