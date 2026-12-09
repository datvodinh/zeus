import { act, renderHook } from "@testing-library/react";
import { expect, test } from "vitest";
import { holdQuote, type Quote, quoteLines, useQuote } from "./quotes.ts";

const quote = (over: Partial<Quote> = {}): Quote => ({
  path: "src/a.ts",
  startLine: 3,
  endLine: 5,
  side: "new",
  text: "code",
  ...over,
});

test("quoteLines is one number for a single line and a range otherwise", () => {
  expect(quoteLines({ startLine: 4, endLine: 4 })).toBe("4");
  expect(quoteLines({ startLine: 4, endLine: 9 })).toBe("4–9");
});

test("a held quote is seen by its thread only, and dropping it clears it", () => {
  const mine = renderHook(() => useQuote("quotes-a"));
  const other = renderHook(() => useQuote("quotes-b"));
  expect(mine.result.current).toBeUndefined();
  act(() => holdQuote("quotes-a", quote()));
  expect(mine.result.current?.path).toBe("src/a.ts");
  expect(other.result.current).toBeUndefined();
  act(() => holdQuote("quotes-a", null));
  expect(mine.result.current).toBeUndefined();
});

test("holding another quote for the same thread replaces the first", () => {
  const { result } = renderHook(() => useQuote("quotes-c"));
  act(() => holdQuote("quotes-c", quote({ path: "one.ts" })));
  act(() => holdQuote("quotes-c", quote({ path: "two.ts" })));
  expect(result.current?.path).toBe("two.ts");
  act(() => holdQuote("quotes-c", null));
});
