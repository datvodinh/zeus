import { lookOf } from "@app/ui";
import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import type { Now } from "./now.ts";
import { Tail } from "./Tail.tsx";

const look = lookOf("p1", "crown.sky");
const doing = (words: string): Now => ({ mood: "work", item: "laptop", words, live: true });
const ready: Now = { mood: "ready", item: "", words: "", live: false };
const line = () => screen.getByTestId("tail");

beforeEach(() => vi.useFakeTimers({ shouldAdvanceTime: true }));
afterEach(() => vi.useRealTimers());

const wait = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

test("steps that pass in a flash do not flicker: each stands for most of a second", async () => {
  const { rerender } = render(<Tail now={doing("Reading a.ts")} look={look} />);
  await wait(1000);
  rerender(<Tail now={doing("Reading b.ts")} look={look} />);
  expect(line().textContent).toBe("Reading b.ts");
  await wait(100);
  rerender(<Tail now={doing("Reading c.ts")} look={look} />);
  await wait(100);
  rerender(<Tail now={doing("Reading d.ts")} look={look} />);
  expect(line().textContent).toBe("Reading b.ts");
  await wait(900);
  expect(line().textContent).toBe("Reading d.ts");
});

test("the end of the work shows at once", async () => {
  const { rerender } = render(<Tail now={doing("Reading a.ts")} look={look} />);
  await wait(1000);
  rerender(<Tail now={doing("Reading b.ts")} look={look} />);
  rerender(<Tail now={ready} look={look} />);
  expect(line().dataset.mood).toBe("ready");
  expect(screen.queryByTestId("presence")).toBeNull();
});

test("it opens the steps in hand while the work goes on, and is no button after", async () => {
  const onOpen = vi.fn();
  const { rerender } = render(<Tail now={doing("Running it")} look={look} onOpen={onOpen} />);
  await userEvent.setup({ advanceTimers: vi.advanceTimersByTime }).click(line());
  expect(onOpen).toHaveBeenCalledTimes(1);
  rerender(<Tail now={ready} look={look} onOpen={onOpen} />);
  expect(line().tagName).toBe("DIV");
});
