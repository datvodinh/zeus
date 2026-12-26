import type { RemoteState } from "@app/client";
import { act, cleanup } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { FakeClient } from "../../../test/fakeClient.ts";
import { renderScreen } from "../../../test/render.tsx";
import { useRemote } from "./useRemote.ts";

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
  hide("visible");
});

function hide(state: "hidden" | "visible") {
  Object.defineProperty(document, "visibilityState", { value: state, configurable: true });
  act(() => {
    document.dispatchEvent(new Event("visibilitychange"));
  });
}

function Page() {
  useRemote("m1", "you");
  return null;
}

/** The remote desktop's view, faked: whether you drive it, and what the hook did with it. */
function show() {
  const view = {
    state: { phase: "live", driving: true } as RemoteState,
    did: [] as string[],
    controls: { release: () => view.did.push("release") },
    handBack: () => {
      view.did.push("hand back");
      view.state = { ...view.state, driving: false };
      return Promise.resolve();
    },
    close: () => view.did.push("close"),
  };
  const client = Object.assign(new FakeClient(), { openRemote: () => view });
  renderScreen(<Page />, { client });
  return view;
}

/** Lets `ms` pass. */
function pass(ms: number) {
  act(() => {
    vi.advanceTimersByTime(ms);
  });
}

test("a hidden tab lets go of what is held at once and hands back after two minutes", () => {
  const view = show();
  hide("hidden");
  expect(view.did).toEqual(["release"]);
  pass(119_999);
  expect(view.did).toEqual(["release"]);
  pass(1);
  expect(view.did).toEqual(["release", "hand back"]);
});

test("coming back within two minutes keeps control; leaving the page closes the view", () => {
  const view = show();
  hide("hidden");
  pass(60_000);
  hide("visible");
  pass(300_000);
  expect(view.did).toEqual(["release"]);
  cleanup();
  expect(view.did).toEqual(["release", "close"]);
});
