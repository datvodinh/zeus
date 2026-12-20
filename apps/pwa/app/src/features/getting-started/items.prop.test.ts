import * as fc from "fast-check";
import { expect, test } from "vitest";
import { itemsOf } from "./items.ts";

// Bug: the item ticked as soon as the broker had its App, though an App installed on no repository reaches none and
// New Project then listed nothing.
test("the GitHub App item is done exactly when the App is there and reaches a repository", () => {
  // Property: for any facts, done is app && repositories > 0, and the project item waits on it and a computer.
  fc.assert(
    fc.property(
      fc.record({
        passkeys: fc.nat(3),
        computers: fc.nat(3),
        app: fc.boolean(),
        repositories: fc.nat(5),
        projects: fc.nat(3),
      }),
      (f) => {
        const items = itemsOf(f);
        const github = items.find((i) => i.key === "github");
        const project = items.find((i) => i.key === "project");
        expect(github?.done).toBe(f.app && f.repositories > 0);
        expect(project?.waits).toBe(!(f.computers > 0 && f.app && f.repositories > 0));
      },
    ),
  );
});
