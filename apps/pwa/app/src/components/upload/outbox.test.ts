import { beforeEach, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { messageItem } from "../../test/feedItems.ts";
import { manual, textFile } from "../../test/transport.ts";
import { Outbox } from "./outbox.ts";
import { Uploads } from "./uploads.ts";

beforeEach(() => {
  URL.createObjectURL = vi.fn(() => "blob:preview");
  URL.revokeObjectURL = vi.fn();
});

function start() {
  const { t, calls } = manual();
  const u = new Uploads(t);
  const pause = vi.fn(async () => {});
  const box = new Outbox(u, pause);
  const fake = new FakeClient();
  let n = 0;
  fake.on("chatSend", () => ({ case: "accepted", value: { id: `m${++n}` } }));
  return { u, calls, box, fake, pause, send: (text: string) => box.send(fake.asClient(), "p1", text) };
}
const states = (box: Outbox) => box.posts.map((p) => [p.text, p.state]);
const texts = (fake: FakeClient) => fake.sentOf("chatSend").map((v) => v.text);

test("a message stands in the chat at once and takes the tray's files with it", async () => {
  const { u, box, fake, send } = start();
  u.reference("p1", "outputs/plan.md", 10, "text/markdown");
  send("look");
  expect(states(box)).toEqual([["look", "waits"]]);
  expect(u.tray("p1")).toEqual([]);
  await vi.waitFor(() => expect(box.posts[0]?.state).toBe("sent"));
  expect(fake.sentOf("chatSend")[0].attachments).toEqual([
    { ref: { case: "path", value: "outputs/plan.md" } },
  ]);
});

test("a message waits for its upload, and the next one waits behind it", async () => {
  const { u, calls, box, fake, send } = start();
  u.upload("p1", textFile("shot.png", "image/png"));
  send("see");
  send("and this");
  await Promise.resolve();
  expect(texts(fake)).toEqual([]);
  calls[0]?.ok();
  await vi.waitFor(() => expect(texts(fake)).toEqual(["see", "and this"]));
  expect(box.posts.map((p) => p.state)).not.toContain("failed");
});

test("without a connection it waits, and goes when there is one", async () => {
  const { box, fake, send } = start();
  fake.connection = "offline";
  send("later");
  await Promise.resolve();
  expect(states(box)).toEqual([["later", "waits"]]);
  fake.setConnection("open");
  await vi.waitFor(() => expect(texts(fake)).toEqual(["later"]));
});

test("a refused upload leaves the message not sent; Retry sends both again", async () => {
  const { u, calls, box, fake, send } = start();
  u.upload("p1", textFile("a.txt"));
  send("here");
  calls[0]?.fail("Files are up to 25 MB");
  await vi.waitFor(() => expect(box.posts[0]?.state).toBe("failed"));
  expect(box.posts[0]?.why).toBe("Files are up to 25 MB");
  expect(texts(fake)).toEqual([]);
  box.retry(fake.asClient(), box.posts[0]?.id ?? "");
  calls[1]?.ok();
  await vi.waitFor(() => expect(texts(fake)).toEqual(["here"]));
});

test("a broker that is starting up is asked twice more, then the message is not sent", async () => {
  const { box, fake, pause, send } = start();
  fake.fail("chatSend", "unavailable", "Starting");
  send("hi");
  await vi.waitFor(() => expect(box.posts[0]?.state).toBe("failed"));
  expect(pause.mock.calls).toEqual([[1000], [2000]]);
  expect(new Set(fake.sentOf("chatSend").map((v) => v.clientId)).size).toBe(1);
});

test("a refusal is not asked again, and Edit gives the words and the files back", async () => {
  const { u, box, fake, pause, send } = start();
  fake.fail("chatSend", "invalid", "Too long");
  u.reference("p1", "a.md", 1, "text/markdown");
  send("long");
  await vi.waitFor(() => expect(box.posts[0]?.why).toBe("Too long"));
  expect(pause).not.toHaveBeenCalled();
  expect(box.take(box.posts[0]?.id ?? "")).toBe("long");
  expect(box.posts).toEqual([]);
  expect(u.tray("p1")).toHaveLength(1);
});

test("with a failed upload in the tray Send refuses at once with its words", async () => {
  const { u, calls, box, send } = start();
  u.upload("p1", textFile("a.txt"));
  calls[0]?.fail("Files are up to 25 MB");
  await vi.waitFor(() => expect(u.tray("p1")[0]?.state).toBe("failed"));
  expect(() => send("x")).toThrow("Files are up to 25 MB");
  expect(box.posts).toEqual([]);
});

test("the message of the stream takes the place of the one that waited, under the same key", async () => {
  const { box, send } = start();
  send("same words");
  await vi.waitFor(() => expect(box.posts[0]?.state).toBe("sent"));
  const post = box.posts[0]?.id ?? "";
  const items = ["m0", "m1"].map((id) => messageItem({ id, author: "human", text: "same words" }));
  const found = box.pair(items, box.posts);
  expect([...found]).toEqual([["m1", post]]);
  box.arrived(found);
  expect(box.posts).toEqual([]);
  expect(box.keyOf("m1")).toBe(post);
  expect(box.keyOf("m0")).toBe("m0");
});
