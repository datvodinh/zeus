import { act, renderHook } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { navigate } from "../../lib/router.ts";
import { closePip, usePip } from "../../lib/window/pip.ts";
import { useFloat } from "./useFloat.ts";

afterEach(() => act(() => closePip()));

test.each([
  ["elsewhere while an agent drives", "/inbox", true, "t1"],
  ["elsewhere while nobody drives", "/inbox", false, ""],
  ["for its thread", "/t/t1", true, ""],
  ["for its machine", "/machines/m1", true, ""],
])("leaving a screen %s", (_, to, driven, floats) => {
  history.replaceState(null, "", "/machines/m1/desktops/run%3Ar1");
  const pip = renderHook(() => usePip());
  const page = renderHook(() => useFloat("t1", "m1", driven));
  act(() => navigate(to));
  act(() => page.unmount());
  expect(pip.result.current.thread).toBe(floats);
});
