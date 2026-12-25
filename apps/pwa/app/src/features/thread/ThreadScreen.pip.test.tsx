import type { ThreadView } from "@app/client";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { closePip, floatPip, pipNow } from "../../lib/window/pip.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { wrapper } from "../../test/render.tsx";
import { threadView, threadVm } from "../../test/vm.ts";
import { ThreadScreen } from "./ThreadScreen.tsx";

afterEach(() => closePip());

const live = { run: "run-pip", live: true, driving: "agent", caption: "Safari" } as ThreadView["screen"];
const working = threadView({ screen: live, thread: threadVm({ state: "working" }) });

function page() {
  const c = new FakeClient();
  c.threads.set("t1", working);
  const { Wrap } = wrapper({ client: c });
  return { c, ...render(<ThreadScreen id="t1" />, { wrapper: Wrap }) };
}

test("leaving a thread whose screen was not open floats nothing", () => {
  page().unmount();
  expect(pipNow().thread).toBe("");
});

test("leaving one that finished while you watched floats nothing", async () => {
  const { c, unmount } = page();
  await userEvent.click(screen.getByTestId("screen-open"));
  c.threads.set("t1", { ...working, thread: threadVm({ state: "done" }) });
  act(() => c.emit("thread:t1"));
  await waitFor(() => expect(screen.getByTestId("presence").textContent).toBe("Done"));
  unmount();
  expect(pipNow().thread).toBe("");
});

test("opening the thread again closes its tile", () => {
  floatPip("t1");
  page();
  expect(pipNow().thread).toBe("");
});
