import { act, renderHook } from "@testing-library/react";
import { expect, test } from "vitest";
import { holdQuote, type Quote, useQuote } from "./quotes.ts";

const quote = (over: Partial<Quote> = {}): Quote => ({
  path: "src/a.ts",
  startLine: 3,
  endLine: 5,
  side: "new",
  text: "code",
  ...over,
});

test("holding another quote for the same thread replaces the first", () => {
  const { result } = renderHook(() => useQuote("quotes-c"));
  act(() => holdQuote("quotes-c", quote({ path: "one.ts" })));
  act(() => holdQuote("quotes-c", quote({ path: "two.ts" })));
  expect(result.current?.path).toBe("two.ts");
  act(() => holdQuote("quotes-c", null));
});
