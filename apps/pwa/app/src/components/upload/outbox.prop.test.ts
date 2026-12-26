import type { Item } from "@app/client";
import * as fc from "fast-check";
import { expect, test } from "vitest";
import { sizeOf } from "../../feed/rows.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { messageItem } from "../../test/feedItems.ts";
import { manual } from "../../test/transport.ts";
import { Outbox } from "./outbox.ts";
import { Uploads } from "./uploads.ts";

const flush = () => new Promise<void>((done) => setTimeout(done, 0));

// The arrow said New for your own message when you scrolled up before it had landed (1.30.0): what was on its way did
// not count. Rule: a feed gets larger when you send and when others write, and never when a message of yours lands.
test("a feed is as large when your message lands as while it was on its way", async () => {
  const step = fc.oneof(
    fc.record({ do: fc.constant("send" as const), text: fc.constantFrom("Yes", "Go on") }),
    fc.record({ do: fc.constantFrom("lands", "accepted", "other", "draws") }),
  );
  await fc.assert(
    fc.asyncProperty(fc.array(step, { maxLength: 24 }), async (steps) => {
      const box = new Outbox(new Uploads(manual().t));
      const fake = new FakeClient();
      const items: Item[] = [];
      const waits: { id: string; text: string; accept: () => void; landed: boolean }[] = [];
      let n = 0;
      fake.on("chatSend", ({ text }: { text: string }) => {
        const id = `m${++n}`;
        return new Promise((done) => {
          waits.push({ id, text, landed: false, accept: () => done({ case: "accepted", value: { id } }) });
        });
      });
      const lands = () => {
        const one = waits.find((w) => !w.landed);
        if (!one) return;
        one.landed = true;
        items.push(messageItem({ id: one.id, author: "human", text: one.text }));
      };
      let wrote = 0;
      for (const s of steps) {
        if (s.do === "send") {
          box.send(fake.asClient(), "p1", s.text, { after: items.at(-1)?.id });
          wrote += 1;
        } else if (s.do === "lands") lands();
        else if (s.do === "accepted") waits.at(-1)?.accept();
        else if (s.do === "draws") box.arrived(box.pair(items, box.posts));
        else {
          items.push(messageItem({ id: `c${items.length}`, text: "Noted." }));
          wrote += 1;
        }
        // oxlint-disable-next-line no-await-in-loop -- each step comes after the one before it
        await flush();
        expect(sizeOf(items, false) + box.late(items, box.posts).length).toBe(wrote);
      }
    }),
    { numRuns: 200 },
  );
});
