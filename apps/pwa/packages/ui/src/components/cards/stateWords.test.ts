import { expect, test } from "vitest";
import { stateWords } from "./stateWords.ts";

test("every thread state has its words", () => {
  expect(stateWords).toEqual({
    working: "Working",
    needs_you: "Needs you",
    review_ready: "Review ready",
    done: "Done",
    failed: "Failed",
    paused: "Paused",
  });
});
