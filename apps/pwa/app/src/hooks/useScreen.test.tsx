import type { ScreenFrame } from "@app/client";
import { act, renderHook } from "@testing-library/react";
import { expect, test } from "vitest";
import { wrapper } from "../test/render.tsx";
import { useScreen } from "./useScreen.ts";

const frame = (run: string, over: Partial<ScreenFrame> = {}): ScreenFrame => ({
  run,
  url: "data:image/jpeg;base64,AAAA",
  width: 1280,
  height: 800,
  frame: 1,
  ...over,
});

test("has no frame until one arrives, then the latest one", () => {
  const { client, Wrap } = wrapper();
  const { result } = renderHook(() => useScreen("us-run-1"), { wrapper: Wrap });
  expect(result.current).toBeNull();
  expect(client.screens()).toEqual(["us-run-1"]);
  act(() => client.pushFrame(frame("us-run-1")));
  act(() => client.pushFrame(frame("us-run-1", { frame: 2 })));
  expect(result.current?.frame).toBe(2);
});

test("with no run, or switched off, it watches nothing", () => {
  const { client, Wrap } = wrapper();
  renderHook(() => useScreen(undefined), { wrapper: Wrap });
  renderHook(() => useScreen("us-run-2", false), { wrapper: Wrap });
  expect(client.screens()).toEqual([]);
});

test("unmounting stops watching the run", () => {
  const { client, Wrap } = wrapper();
  const { unmount } = renderHook(() => useScreen("us-run-3"), { wrapper: Wrap });
  unmount();
  expect(client.screens()).toEqual([]);
});

test("a screen opened again shows the run's last picture until a new frame comes", () => {
  const { client, Wrap } = wrapper();
  const first = renderHook(() => useScreen("us-run-4"), { wrapper: Wrap });
  act(() => client.pushFrame(frame("us-run-4", { frame: 7 })));
  first.unmount();
  const again = renderHook(() => useScreen("us-run-4"), { wrapper: Wrap });
  expect(again.result.current?.frame).toBe(7);
  expect(again.result.current?.video).toBeUndefined();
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

test("a video frame is shown but never kept as the last picture", () => {
  const { client, Wrap } = wrapper();
  const video = {} as MediaStream;
  const first = renderHook(() => useScreen("us-run-6"), { wrapper: Wrap });
  act(() => client.pushFrame(frame("us-run-6", { url: "", video })));
  expect(first.result.current?.video).toBe(video);
  first.unmount();
  const again = renderHook(() => useScreen("us-run-6"), { wrapper: Wrap });
  expect(again.result.current).toBeNull();
});

test("changing the run drops the old run's frame", () => {
  const { client, Wrap } = wrapper();
  const { result, rerender } = renderHook(({ run }) => useScreen(run), {
    wrapper: Wrap,
    initialProps: { run: "us-run-7" },
  });
  act(() => client.pushFrame(frame("us-run-7")));
  rerender({ run: "us-run-8" });
  expect(result.current).toBeNull();
  expect(client.screens()).toEqual(["us-run-8"]);
});
