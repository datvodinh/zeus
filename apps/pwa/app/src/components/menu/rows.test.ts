import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project } from "../../test/render.tsx";
import { projectMenu, scheduleMenu } from "./rows.ts";

test("a project's menu is Pin, Mute, Settings, Archive, and a flag flips then reloads the list", async () => {
  const fake = new FakeClient();
  const reload = vi.fn();
  const m = projectMenu(fake.asClient(), project({ id: "p1", muted: true }), reload);
  expect(m.items.map((i) => i.label)).toEqual(["Pin", "Unmute", "Settings…", "Archive"]);
  m.items[1]?.onSelect();
  m.items[3]?.onSelect();
  await vi.waitFor(() => expect(reload).toHaveBeenCalledTimes(2));
  expect(fake.sentOf("projectFlags")).toEqual([
    { id: "p1", muted: false },
    { id: "p1", archived: true },
  ]);
});

test("a schedule's menu is Run Now, then Pause while it runs or Resume while paused", () => {
  const fake = new FakeClient();
  const on = scheduleMenu(fake.asClient(), { id: "s1", name: "Nightly", state: "active" });
  expect(on.items.map((i) => i.label)).toEqual(["Run Now", "Pause"]);
  const off = scheduleMenu(fake.asClient(), { id: "s1", name: "Nightly", state: "paused" });
  expect(off.items.map((i) => i.label)).toEqual(["Run Now", "Resume"]);
  off.items[0]?.onSelect();
  expect(fake.sentOf("scheduleAct")).toEqual([{ id: "s1", action: "run_now" }]);
});
