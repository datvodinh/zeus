import type { Client } from "@app/client";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { answerBridge } from "./bridge.ts";

const row = { key: "ship", valueJson: '{"done": true}', by: "Dana", updatedMs: 5n };
const call = (op: string, more: { key?: string; value?: string } = {}) => ({
  bridge: 1 as const,
  id: 1,
  op,
  ...more,
});

test("a page's calls reach its own rows with the app's session, and a preview's writes are refused", async () => {
  const fake = new FakeClient()
    .on("artifactRows", () => ({ case: "artifactRows", value: { rows: [row] } }))
    .on("artifactRowPut", () => ({
      case: "artifactRow",
      value: { row: { ...row, valueJson: "false", updatedMs: 6n } },
    }))
    .on("artifactRowDelete", () => ({ case: "artifactRow", value: {} }));
  const c = fake as unknown as Client;

  expect(await answerBridge(c, "p1", "board", call("list"), false)).toEqual([
    { key: "ship", value: '{"done": true}', by: "Dana", updated: 5 },
  ]);
  await expect(
    answerBridge(c, "p1", "board", call("put", { key: "ship", value: "false" }), false),
  ).rejects.toThrow("A preview only reads");
  await expect(answerBridge(c, "p1", "board", call("remove", { key: "ship" }), false)).rejects.toThrow();
  expect(fake.sentOf("artifactRowPut")).toEqual([]);

  expect(await answerBridge(c, "p1", "board", call("put", { key: "ship", value: "false" }), true)).toEqual({
    key: "ship",
    value: "false",
    by: "Dana",
    updated: 6,
  });
  expect(await answerBridge(c, "p1", "board", call("remove", { key: "ship" }), true)).toBeNull();
  expect(fake.sentOf("artifactRowPut")).toEqual([
    { project: "p1", name: "board", key: "ship", valueJson: "false" },
  ]);
  expect(fake.sentOf("artifactRowDelete")).toEqual([{ project: "p1", name: "board", key: "ship" }]);
  await expect(answerBridge(c, "p1", "board", call("drop"), true)).rejects.toThrow("The bridge has no drop.");
});
