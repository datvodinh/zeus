import type { Item } from "@app/client";
import * as fc from "fast-check";
import { expect, test } from "vitest";
import { agentItem, item, messageItem, toolItem, youItem } from "../test/feedItems.ts";
import { questionVm, threadVm } from "../test/vm.ts";
import { rowsOf, sizeOf } from "./rows.ts";

const kinds: (() => Item)[] = [
  () => messageItem({ text: "Noted." }),
  () => youItem({ text: "Go on" }),
  () => agentItem("Done."),
  () => toolItem({ native: "Bash" }),
  () => toolItem({ native: "ToolSearch" }),
  () => item("thought", { text: "hm" }),
  () => item("thread", { thread: threadVm({ id: "t1" }) }),
  () => item("question", { question: questionVm() }),
  () => item("question", { question: questionVm({ state: "answered" }) }),
  () => item("turnEnd", { reason: "end_turn" }),
  () => item("turnEnd", { reason: "max_tokens" }),
];

// The arrow said New as soon as the agent stopped working (1.30.0): it counted what a feed keeps, also what it does not
// draw. Rule: whatever comes last, the feed gets larger exactly when it draws more.
test("a feed gets larger exactly when what came is drawn", () => {
  const kind = fc.nat({ max: kinds.length - 1 });
  fc.assert(
    fc.property(fc.array(kind, { maxLength: 12 }), kind, fc.boolean(), (before, next, inThread) => {
      const was = before.map((k) => (kinds[k] as () => Item)());
      const now = [...was, (kinds[next] as () => Item)()];
      const drawn = (items: Item[]) =>
        JSON.stringify(rowsOf(items, inThread), (key, v) => (key === "ms" ? 0 : v));
      const grew = sizeOf(now, inThread) - sizeOf(was, inThread);
      expect(grew).toBe(drawn(now) === drawn(was) ? 0 : 1);
    }),
  );
});
