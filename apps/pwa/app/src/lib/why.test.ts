import { expect, test } from "vitest";
import { because, refusalOf, whyOf } from "./why.ts";

const plain = { "content-type": "text/plain; charset=utf-8" };

test("what failed is said with why, and alone when nothing says why", () => {
  expect(because("Couldn’t start the project", new Error("Mini isn't here"))).toBe(
    "Couldn’t start the project: Mini isn’t here",
  );
  expect(because("Couldn’t start the project", new Error(""))).toBe("Couldn’t start the project");
  expect(because("Couldn’t start the project", undefined)).toBe("Couldn’t start the project");
});

test.each(["Failed to fetch", "Load failed", "NetworkError when attempting to fetch resource."])(
  "no answer at all (%s) says the broker can't be reached",
  (words) => {
    expect(whyOf(new TypeError(words))).toBe("The broker can’t be reached");
  },
);

test.each([
  [503, plain, "the project's machine is offline", "the project’s machine is offline"],
  [404, plain, "no such version", "It’s no longer there: no such version"],
  [404, plain, "404 page not found\n", "It’s no longer there"],
  [404, { "content-type": "text/html" }, "<html>", "It’s no longer there"],
  [502, { "content-type": "text/html" }, "<html>", "The server answered 502 Bad Gateway"],
])("an answer %i says what the broker said, never a page", async (status, headers, body, want) => {
  const r = new Response(body, { status, statusText: "Bad Gateway", headers });
  expect((await refusalOf(r)).message).toBe(want);
});
