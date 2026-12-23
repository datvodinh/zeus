import { act, renderHook } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { wrapper } from "../../test/render.tsx";
import { usePairCode } from "./usePairCode.ts";

afterEach(() => {
  vi.useRealTimers();
});

function client(expiresIn = 600000) {
  let n = 0;
  return new FakeClient().on("setupCodeCreate", () => {
    n++;
    return {
      case: "setupCode",
      value: {
        code: `CODE-${n}`,
        command: `curl install | sh -s CODE-${n}`,
        windowsCommand: `irm install | iex CODE-${n}`,
        expiresMs: BigInt(Date.now() + expiresIn),
      },
    };
  });
}

function platform(p: string) {
  vi.spyOn(navigator, "platform", "get").mockReturnValue(p);
}

test.each([
  ["Win32", 2],
  ["MacIntel", 0],
  ["Linux x86_64", 1],
  ["", 1],
])("on %j the system picked is %d", (p, os) => {
  platform(p);
  const { Wrap } = wrapper({ client: client() });
  const { result } = renderHook(() => usePairCode(), { wrapper: Wrap });
  expect(result.current.os).toBe(os);
});

test("a code that runs out is replaced, never silently: the old command is marked expired until you copy", async () => {
  vi.useFakeTimers();
  vi.stubGlobal("navigator", { platform: "MacIntel", clipboard: { writeText: () => Promise.resolve() } });
  const c = client(20000);
  const { Wrap } = wrapper({ client: c });
  const { result } = renderHook(() => usePairCode(), { wrapper: Wrap });
  await act(() => vi.advanceTimersByTimeAsync(0));
  expect(result.current.code).toBe("CODE-1");
  expect(result.current.expired).toBe(false);
  await act(() => vi.advanceTimersByTimeAsync(15000));
  expect(result.current.code).toBe("CODE-1");
  await act(() => vi.advanceTimersByTimeAsync(10000));
  expect(result.current.code).toBe("CODE-2");
  expect(result.current.expired).toBe(true);
  act(() => result.current.copy());
  expect(result.current.expired).toBe(false);
});

test("copy puts the command on the clipboard and says Copied for a second and a half", async () => {
  vi.useFakeTimers();
  platform("MacIntel");
  const writeText = vi.fn(() => Promise.resolve());
  vi.stubGlobal("navigator", { platform: "MacIntel", clipboard: { writeText } });
  const { Wrap } = wrapper({ client: client() });
  const { result } = renderHook(() => usePairCode(), { wrapper: Wrap });
  await act(() => vi.advanceTimersByTimeAsync(0));
  await act(async () => {
    result.current.copy();
    await Promise.resolve();
  });
  expect(writeText).toHaveBeenCalledWith("curl install | sh -s CODE-1");
  expect(result.current.copied).toBe(true);
  await act(() => vi.advanceTimersByTimeAsync(1500));
  expect(result.current.copied).toBe(false);
});
