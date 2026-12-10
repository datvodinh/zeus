import { act, renderHook, waitFor } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { wrapper } from "../test/render.tsx";
import { fleetView } from "../test/vm.ts";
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
  expect(c.sentOf("setupCodeCreate")).toEqual([{ name: "", role: "computer" }]);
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

test("a page whose clock runs ahead of the broker's still gives a code its ten minutes", async () => {
  vi.useFakeTimers();
  vi.stubGlobal("navigator", { platform: "MacIntel", clipboard: { writeText: () => Promise.resolve() } });
  const c = client(-60000);
  const { Wrap } = wrapper({ client: c });
  const { result } = renderHook(() => usePairCode(), { wrapper: Wrap });
  await act(() => vi.advanceTimersByTimeAsync(0));
  expect(result.current.code).toBe("CODE-1");
  expect(result.current.minutesLeft).toBe(10);
  await act(() => vi.advanceTimersByTimeAsync(9 * 60000));
  expect(result.current.code).toBe("CODE-1");
  expect(result.current.expired).toBe(false);
});

test("a code a computer already used is not replaced when it runs out", async () => {
  vi.useFakeTimers();
  const c = new FakeClient().on("setupCodeCreate", () => ({
    case: "setupCode",
    value: {
      id: "sc1",
      state: "waiting",
      code: "CODE-1",
      command: "c",
      windowsCommand: "w",
      expiresMs: BigInt(Date.now() + 20000),
    },
  }));
  c.fleet = fleetView({
    setupCodes: [
      {
        id: "sc1",
        state: "awaiting_approval",
        failure: "",
        expiresMs: Date.now() + 20000,
        machine: "m1",
        machineName: "Mini",
        os: "linux",
        arch: "amd64",
      },
    ],
  });
  const { Wrap } = wrapper({ client: c });
  const { result } = renderHook(() => usePairCode(), { wrapper: Wrap });
  await act(() => vi.advanceTimersByTimeAsync(60000));
  expect(result.current.code).toBe("CODE-1");
  expect(result.current.progress?.state).toBe("awaiting_approval");
  expect(c.sentOf("setupCodeCreate")).toHaveLength(1);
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
