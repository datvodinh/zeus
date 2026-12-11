import type { ThreadView } from "@app/client";
import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { closePip, floatPip, pipNow, settlePip } from "../../lib/pip.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { threadView, threadVm } from "../../test/vm.ts";
import { PipHost } from "./PipTile.tsx";

afterEach(() => {
  closePip();
  settlePip("tr");
});

const live = {
  run: "run-pip",
  live: true,
  driving: "agent",
  caption: "Typing the address",
} as ThreadView["screen"];

function show(path = "/p/p1") {
  history.replaceState(null, "", path);
  const c = new FakeClient();
  c.threads.set(
    "t1",
    threadView({
      thread: threadVm({ title: "Fix login", state: "working", active: true, planNow: 2, planTotal: 5 }),
      screen: live,
    }),
  );
  renderScreen(<PipHost />, { client: c });
  return c;
}

test("nothing floats until a thread is set", () => {
  show();
  expect(screen.queryByTestId("pip")).toBeNull();
});

test("the tile shows the screen, what it does now and the plan count, and watches the run", () => {
  floatPip("t1");
  const c = show();
  const tile = screen.getByTestId("pip");
  expect(tile.textContent).toContain("Typing the address");
  expect(tile.querySelector(".pip-count")?.textContent).toBe("2/5");
  expect(c.screens()).toEqual(["run-pip"]);
});

test("the thread's own page hides it", () => {
  floatPip("t1");
  show("/t/t1");
  expect(screen.queryByTestId("pip")).toBeNull();
});

test("a click opens the thread and closes the tile", () => {
  floatPip("t1");
  show();
  const tile = screen.getByTestId("pip");
  fireEvent.pointerDown(tile, { clientX: 10, clientY: 10 });
  fireEvent.pointerUp(tile, { clientX: 11, clientY: 10 });
  expect(location.pathname).toBe("/t/t1");
  expect(pipNow().thread).toBe("");
});

test("a drag settles it in the nearest corner", () => {
  floatPip("t1");
  show();
  const tile = screen.getByTestId("pip");
  tile.getBoundingClientRect = () => ({ left: 20, top: 700, width: 306, height: 230 }) as DOMRect;
  fireEvent.pointerDown(tile, { clientX: 900, clientY: 100 });
  fireEvent.pointerMove(tile, { clientX: 100, clientY: 700 });
  fireEvent.pointerUp(tile, { clientX: 100, clientY: 700 });
  expect(pipNow().corner).toBe("bl");
  expect(screen.getByTestId("pip").dataset.corner).toBe("bl");
  expect(location.pathname).toBe("/p/p1");
});

test("Close takes it away", async () => {
  floatPip("t1");
  show();
  await userEvent.click(screen.getByTestId("pip-close"));
  expect(screen.queryByTestId("pip")).toBeNull();
});
