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
  // of them fail, its title names it, no file that came goes again, and its page waits as long as an answer for the files
  // is on its way. Once all are answered it has every file, or says what is wrong; Try Again brings the others then.
  await fc.assert(
    fc.asyncProperty(
      fc.record({
        place: fc.constantFrom(...places),
        known: fc.option(fc.constantFrom("", "abc1234")),
        head: fc.constantFrom("", "abc1234", "def5678"),
        noPull: fc.boolean(),
        pages: fc.integer({ min: 1, max: 4 }),
        noPage: fc.integer({ min: 1, max: 6 }),
        order: fc.infiniteStream(fc.nat()),
      }),
      async ({ place, known, head, noPull, pages, noPage, order }) => {
        const waiting: (() => void)[] = [];
        let [failed, mended, here] = [false, false, 0];
        const later = (fails: boolean, reply: Reply) =>
          new Promise<Reply>((done, fail) =>
            waiting.push(() => {
              if (!fails || mended) return done(reply);
              failed ||= reply.case === "changedFiles";
              fail(new RequestError("unavailable", "It does not answer"));
            }),
          );
        const client = gitClient()
          .on("prGet", () => later(noPull, { case: "pullRequest", value: pullRequest({ headSha: head }) }))
          .on("prFiles", ({ page }) =>
            later(page === noPage, {
              case: "changedFiles",
              value: {
                files: [changedFile({ path: `src/${page}.ts` })],
                nextPage: page < pages ? page + 1 : 0,
              },
            }),
          );
        client.threads.set("t1", threadView({ thread: threadVm({}) }));
        if (known !== null) client.pulls.set("p1", [pullVm({ headSha: known })]);
        const answered = async () => {
          while (waiting.length) {
            const files = screen.queryAllByTestId("file").length;
            expect(files).toBeGreaterThanOrEqual(here);
            here = files;
            const says =
              screen.queryByTestId("change-loading") ?? (failed && screen.queryByTestId("change-failed"));
            expect(here === pages || says).toBeTruthy();
            expect(screen.getByTestId("title").textContent).toMatch(/^(#7|Fix the login page)$/);
            const answers = waiting.splice(Number(order.next().value) % waiting.length, 1)[0];
            // oxlint-disable-next-line no-await-in-loop -- one answer after the other is what is tried
            await act(() => Promise.resolve(answers?.()));
          }
          expect(screen.queryByTestId("change-loading")).toBeNull();
        };
        try {
          renderScreen(<ChangePage place={place} />, { client });
          await answered();
          expect(screen.queryAllByTestId("file")).toHaveLength(Math.min(pages, noPage - 1));
          expect(screen.queryAllByTestId("change-failed")).toHaveLength(noPage <= pages ? 1 : 0);
          if (noPage > pages) return;
          [failed, mended] = [false, true];
          act(() => screen.getByTestId("try-again").click());
          await answered();
          expect(screen.queryAllByTestId("file")).toHaveLength(pages);
          expect(screen.queryByTestId("change-failed")).toBeNull();
        } finally {
          cleanup();
        }
      },
    ),
    { numRuns: 60 },
  );
});
