import type { ThreadView } from "@app/client";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { closePip, floatPip, pipNow } from "../../lib/pip.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { wrapper } from "../../test/render.tsx";
import { threadView, threadVm } from "../../test/vm.ts";
import { ThreadScreen } from "./ThreadScreen.tsx";

afterEach(() => closePip());

const live = { run: "run-pip", live: true, driving: "agent", caption: "Safari" } as ThreadView["screen"];

function page(tv: Partial<ThreadView>) {
  const c = new FakeClient().on("settingsGet", () => ({ case: "settings", value: {} }));
  c.threads.set("t1", threadView({ thread: threadVm({ state: "working" }), ...tv }));
  const { Wrap } = wrapper({ client: c });
  return render(<ThreadScreen id="t1" />, { wrapper: Wrap });
}

test("leaving a working thread with its screen open floats the screen", async () => {
  const { unmount } = page({ screen: live });
  await userEvent.click(screen.getByTestId("screen-open"));
  unmount();
  expect(pipNow().thread).toBe("t1");
});

test.each([
  ["the screen closed", { screen: live }, false],
  ["a finished thread", { screen: live, thread: threadVm({ state: "done" }) }, true],
])("leaving with %s floats nothing", async (_, tv, open) => {
  const { unmount } = page(tv);
  if (open) await userEvent.click(screen.getByTestId("screen-open"));
  unmount();
  expect(pipNow().thread).toBe("");
});

test("opening the thread again closes its tile", () => {
  floatPip("t1");
  page({ screen: live });
  expect(pipNow().thread).toBe("");
});
