import { act, renderHook } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { wrapper } from "../../test/render.tsx";
import { desktopVm } from "../../test/vm.ts";
import { useDesktop, watchKey } from "./useDesktop.ts";

const frame = (url: string) => ({ run: "", url, width: 320, height: 200, frame: 1 });

test.each([
  ["the real screen's tile", { id: "host:m1", kind: "host" as const }, true, true, "host:m1"],
  ["the real screen's page", { id: "host:m1", kind: "host" as const }, false, true, "host:m1"],
  ["an agent's tile, by its desktop", { id: "run:r1", run: "r1" }, true, true, "run:r1"],
  [
    "the real screen lent to a run, full, by the run",
    { id: "host:m1", kind: "host" as const, run: "r1" },
    false,
    true,
    "run:r1",
  ],
  ["an off desktop", { id: "host:m1", state: "off" as const }, true, true, ""],
  ["a booting desktop", { id: "host:m1", state: "booting" as const }, true, true, ""],
  ["a locked real screen", { id: "host:m1", kind: "host" as const }, true, false, ""],
])("%s is watched as %j", (_, over, thumb, on, want) => {
  expect(watchKey(desktopVm(over), thumb, on)).toBe(want);
});

test("a tile watches the thumbnail while mounted, shows each frame, and keeps the last for the next mount", () => {
  const client = new FakeClient();
  const { Wrap } = wrapper({ client });
  const d = desktopVm({ id: "host:m9" });
  const first = renderHook(() => useDesktop(d, true), { wrapper: Wrap });
  expect(client.desktops()).toEqual(["host:m9 thumb"]);
  expect(first.result.current).toBeNull();
  act(() => client.pushDesktop("host:m9", frame("data:a")));
  expect(first.result.current?.url).toBe("data:a");
  first.unmount();
  expect(client.desktops()).toEqual([]);
  const again = renderHook(() => useDesktop(d, true), { wrapper: Wrap });
  expect(again.result.current?.url).toBe("data:a");
});

test("nothing is watched for a desktop that is not ready", () => {
  const client = new FakeClient();
  const { Wrap } = wrapper({ client });
  renderHook(() => useDesktop(desktopVm({ state: "off" }), true), { wrapper: Wrap });
  expect(client.desktops()).toEqual([]);
});
