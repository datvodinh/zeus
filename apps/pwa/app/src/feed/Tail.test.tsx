import { lookOf } from "@app/ui";
import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { type Now, says } from "./now.ts";
import { Tail } from "./Tail.tsx";

const look = lookOf("p1", "crown.sky");
const doing = (words: string): Now => ({ mood: "work", item: "laptop", words, lingers: 0 });
const line = () => screen.queryByTestId("tail");
const words = () => line()?.textContent;

beforeEach(() => vi.useFakeTimers({ shouldAdvanceTime: true }));
afterEach(() => vi.useRealTimers());

const wait = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

function tail(now: Now, onOpen?: () => void) {
  const show = (to: Now) => <Tail now={to} look={look} onOpen={onOpen} />;
  const { rerender } = render(show(now));
  return (to: Now) => rerender(show(to));
}

test("steps that pass in a flash do not flicker: each stands for most of a second", async () => {
  const say = tail(doing("Reading a.ts"));
  await wait(1000);
  say(doing("Reading b.ts"));
  expect(words()).toBe("Reading b.ts");
  await wait(100);
  say(doing("Reading c.ts"));
  await wait(100);
  say(doing("Reading d.ts"));
  expect(words()).toBe("Reading b.ts");
  await wait(900);
  expect(words()).toBe("Reading d.ts");
});

test("the mascot is one and the same from step to step", () => {
  const say = tail({ mood: "think", item: "", words: "Thinking", lingers: 0 }, vi.fn());
  const face = screen.getByTestId("glass");
  say(doing("Running it"));
  expect(screen.getByTestId("glass")).toBe(face);
});

test("once the work is done the mascot is gone and its words stay, at once", async () => {
  const say = tail(doing("Reading a.ts"));
  await wait(1000);
  say(doing("Reading b.ts"));
  expect(line()?.classList.contains("live")).toBe(true);
  say(says("Done in 4 min"));
  expect(words()).toBe("Done in 4 min");
  expect(line()?.classList.contains("live")).toBe(false);
  expect(line()?.dataset.mood).toBeUndefined();
});

test("with nothing to say the line fades and leaves", async () => {
  const say = tail(doing("Reading a.ts"));
  say(says());
  await wait(50);
  expect(line()?.classList.contains("goes")).toBe(true);
  await wait(200);
  expect(line()).toBeNull();
  say(says("Paused"));
  expect(line()?.classList.contains("new")).toBe(true);
});

test("work that goes on within a moment never leaves", async () => {
  const say = tail(doing("Thinking"));
  say(says("", 700));
  await wait(600);
  say(doing("Thinking"));
  await wait(1000);
  expect(line()?.className).toBe("alive live");
});

test("it opens the steps in hand while the work goes on, and is no button after", async () => {
  const onOpen = vi.fn();
  const say = tail(doing("Running it"), onOpen);
  await userEvent.setup({ advanceTimers: vi.advanceTimersByTime }).click(screen.getByTestId("presence"));
  expect(onOpen).toHaveBeenCalledTimes(1);
  say(says("Done"));
  expect(screen.getByTestId("presence").tagName).toBe("SPAN");
});
