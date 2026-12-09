import { act, renderHook, waitFor } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { wrapper } from "../test/render.tsx";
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

test("asks for a computer's code and shows the command for this system", async () => {
  platform("MacIntel");
  const c = client();
  const { Wrap } = wrapper({ client: c });
  const { result } = renderHook(() => usePairCode(), { wrapper: Wrap });
  expect(result.current.command).toBe("");
  await waitFor(() => expect(result.current.code).toBe("CODE-1"));
  expect(result.current.os).toBe(0);
  expect(result.current.command).toBe("curl install | sh -s CODE-1");
  expect(c.sentOf("setupCodeCreate")).toEqual([{ name: "", role: "computer", env: "dev" }]);
});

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

test("choosing Windows switches to the Windows command of the same code", async () => {
  platform("MacIntel");
  const { Wrap } = wrapper({ client: client() });
  const { result } = renderHook(() => usePairCode(), { wrapper: Wrap });
  await waitFor(() => expect(result.current.code).toBe("CODE-1"));
  act(() => result.current.setOs(2));
  expect(result.current.command).toBe("irm install | iex CODE-1");
});

test("a refused code shows the error and no command", async () => {
  const c = new FakeClient().fail("setupCodeCreate", "denied", "Sign in again");
  const { Wrap } = wrapper({ client: c });
  const { result } = renderHook(() => usePairCode(), { wrapper: Wrap });
  await waitFor(() => expect(result.current.error).toBe("Sign in again"));
  expect(result.current.command).toBe("");
  expect(result.current.code).toBe("");
});

test("a code that runs out is renewed at the next tick", async () => {
  vi.useFakeTimers();
  const c = client(20000);
  const { Wrap } = wrapper({ client: c });
  const { result } = renderHook(() => usePairCode(), { wrapper: Wrap });
  await act(() => vi.advanceTimersByTimeAsync(0));
  expect(result.current.code).toBe("CODE-1");
  await act(() => vi.advanceTimersByTimeAsync(15000));
  expect(result.current.code).toBe("CODE-1");
  await act(() => vi.advanceTimersByTimeAsync(15000));
  expect(result.current.code).toBe("CODE-2");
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

test("without a clipboard, copy does nothing and does not throw", async () => {
  vi.stubGlobal("navigator", { platform: "MacIntel" });
  const { Wrap } = wrapper({ client: client() });
  const { result } = renderHook(() => usePairCode(), { wrapper: Wrap });
  await waitFor(() => expect(result.current.code).toBe("CODE-1"));
  expect(() => result.current.copy()).not.toThrow();
  expect(result.current.copied).toBe(false);
});
