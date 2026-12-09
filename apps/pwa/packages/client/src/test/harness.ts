// Opens a Client on a FakeSocket with timers faked, so backoff, timeouts and grace periods run on the test's clock.
import { vi } from "vitest";
import { Client } from "../client.ts";
import { resetCore } from "./fakeCore.ts";
import { FakeSocket } from "./fakeSocket.ts";

export function setup(): void {
  vi.useFakeTimers();
  FakeSocket.all = [];
  resetCore();
  vi.stubGlobal("WebSocket", FakeSocket);
  // The middle of the jitter range: a backoff waits exactly its base time.
  vi.spyOn(Math, "random").mockReturnValue(0.5);
}

export function teardown(): void {
  vi.useRealTimers();
}

/** Lets promise chains settle without moving the clock. */
export async function settle(): Promise<void> {
  await vi.advanceTimersByTimeAsync(0);
}

export async function pass(ms: number): Promise<void> {
  await vi.advanceTimersByTimeAsync(ms);
}

/** A client whose socket is still connecting. */
export async function connecting(url = "ws://broker.test/v1/ws"): Promise<{ c: Client; ws: FakeSocket }> {
  const c = await Client.open(url);
  return { c, ws: FakeSocket.last() };
}

/** A client whose socket is open. */
export async function opened(): Promise<{ c: Client; ws: FakeSocket }> {
  const r = await connecting();
  r.ws.open();
  await settle();
  return r;
}

/** Keeps a promise's outcome so a test can assert a rejection after the fact without an unhandled one. */
export function outcome<T>(p: Promise<T>): { value?: T; error?: unknown; settled: boolean } {
  const o: { value?: T; error?: unknown; settled: boolean } = { settled: false };
  p.then(
    (value) => {
      o.value = value;
      o.settled = true;
    },
    (error: unknown) => {
      o.error = error;
      o.settled = true;
    },
  );
  return o;
}
