import { RequestError } from "@app/client";
import * as fc from "fast-check";
import { expect, test } from "vitest";
import { createFailed } from "./NewProjectSheet.tsx";

const words: Record<string, (repo: string) => string> = {
  repository_taken: (r) => `${r} belongs to another project`,
  repository_exists: (r) => `${r} exists already: choose it from the list`,
  repository_unreachable: (r) => `The GitHub App can’t push to ${r}`,
  no_github_app: () => "This broker has no GitHub App",
};

// Bug: the sheet looked for the code in the message, but the broker sends it as the code, so every refusal from the
// project's computer read "Couldn’t create the project".
test("a refusal is worded by its code, whatever its message says", () => {
  // Property: the words follow the code alone; a message naming another code changes nothing.
  fc.assert(
    fc.property(
      fc.constantFrom(...Object.keys(words), "internal", "forbidden"),
      fc.oneof(fc.string(), fc.constantFrom(...Object.keys(words))),
      fc.stringMatching(/^[a-z]{1,8}\/[a-z-]{1,12}$/),
      (code, message, repo) => {
        const want = words[code]?.(repo) ?? "Couldn’t create the project";
        expect(createFailed(new RequestError(code, message), repo)).toBe(want);
      },
    ),
  );
});
