import type { ScreenFrame } from "@app/client";
import { act, renderHook } from "@testing-library/react";
import { expect, test } from "vitest";
import { wrapper } from "../../test/render.tsx";
import { useScreen } from "./useScreen.ts";

const frame = (run: string, over: Partial<ScreenFrame> = {}): ScreenFrame => ({
  run,
  url: "data:image/jpeg;base64,AAAA",
  width: 1280,
  height: 800,
  frame: 1,
  ...over,
});

test("a screen opened again shows the run's last picture until a new frame comes", () => {
  const { client, Wrap } = wrapper();
  const first = renderHook(() => useScreen("us-run-4"), { wrapper: Wrap });
  act(() => client.pushFrame(frame("us-run-4", { frame: 7 })));
  first.unmount();
  const again = renderHook(() => useScreen("us-run-4"), { wrapper: Wrap });
  expect(again.result.current?.frame).toBe(7);
});

test("a screen switched off keeps its last picture", () => {
  const { client, Wrap } = wrapper();
  const { result, rerender } = renderHook(({ on }) => useScreen("us-run-5", on), {
    wrapper: Wrap,
    initialProps: { on: true },
  });
  act(() => client.pushFrame(frame("us-run-5", { frame: 3 })));
  rerender({ on: false });
  expect(result.current?.frame).toBe(3);
  expect(client.screens()).toEqual([]);
});
