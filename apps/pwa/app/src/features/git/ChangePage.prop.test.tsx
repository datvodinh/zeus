import { RequestError } from "@app/client";
import { act, cleanup, screen } from "@testing-library/react";
import * as fc from "fast-check";
import { expect, test } from "vitest";
import type { Reply } from "../../test/fakeClient.ts";
import { changedFile, gitClient, pullRequest } from "../../test/gitKit.ts";
import { renderScreen } from "../../test/render.tsx";
import { pullVm, threadView, threadVm } from "../../test/vm.ts";
import { ChangePage } from "./ChangePage.tsx";
import type { Place } from "./places.ts";

const target = { kind: "pull" as const, project: "", repo: "acme/site", number: 7 };
const places: Place[] = [
  { base: "/p/p1", stream: "chat:p1", target: { ...target, project: "p1" } },
  { base: "/t/t1", stream: "thread:t1", target },
];

// Bug: a pull request's page stood on its grey bars for good, without a word, when the pull request came without its
// commit: its files were asked for only once a commit was known.
test("a pull request's page never waits without a question on its way", async () => {
  // Property: whatever is known of a pull request at first, in whatever order its questions are answered and whichever
  // of them fail, its page waits as long as no answer for the files came. Once all are answered it has the files, or
  // says what is wrong and offers to try again. Its title names it all the time.
  await fc.assert(
    fc.asyncProperty(
      fc.record({
        place: fc.constantFrom(...places),
        known: fc.option(fc.constantFrom("", "abc1234")),
        head: fc.constantFrom("", "abc1234", "def5678"),
        fails: fc.record({ prGet: fc.boolean(), prFiles: fc.boolean() }),
        order: fc.infiniteStream(fc.nat()),
      }),
      async ({ place, known, head, fails, order }) => {
        const waiting: (() => void)[] = [];
        const failed = new Set<string>();
        const client = gitClient();
        const asked = (kind: "prGet" | "prFiles", reply: Reply) =>
          client.on(
            kind,
            () =>
              new Promise<Reply>((done, fail) =>
                waiting.push(() => {
                  if (!fails[kind]) return done(reply);
                  failed.add(kind);
                  fail(new RequestError("unavailable", "It does not answer"));
                }),
              ),
          );
        asked("prGet", { case: "pullRequest", value: pullRequest({ headSha: head }) });
        asked("prFiles", { case: "changedFiles", value: { files: [changedFile()] } });
        client.threads.set("t1", threadView({ thread: threadVm({}) }));
        if (known !== null) client.pulls.set("p1", [pullVm({ headSha: known })]);
        try {
          renderScreen(<ChangePage place={place} />, { client });
          for (const pick of order) {
            if (!waiting.length) break;
            const waits = screen.queryByTestId("change-loading") ?? screen.queryByTestId("file");
            expect(waits ?? (failed.has("prFiles") && screen.queryByTestId("change-failed"))).toBeTruthy();
            expect(screen.getByTestId("title").textContent).toMatch(/^(#7|Fix the login page)$/);
            const answers = waiting.splice(pick % waiting.length, 1)[0];
            // oxlint-disable-next-line no-await-in-loop -- one answer after the other is what is tried
            await act(() => Promise.resolve(answers?.()));
          }
          expect(screen.queryByTestId("change-loading")).toBeNull();
          expect(screen.queryAllByTestId("file")).toHaveLength(fails.prFiles ? 0 : 1);
          expect(screen.queryAllByTestId("try-again")).toHaveLength(fails.prFiles ? 1 : 0);
        } finally {
          cleanup();
        }
      },
    ),
    { numRuns: 60 },
  );
});
