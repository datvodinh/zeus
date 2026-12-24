import type { ThreadView } from "@app/client";
import { fireEvent, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { closePip, floatPip, pipNow, settlePip } from "../../lib/window/pip.ts";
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
