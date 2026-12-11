import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { Client, RequestError } from "./client.ts";
import { core } from "./test/fakeCore.ts";
import { FakeSocket } from "./test/fakeSocket.ts";
import { connecting, opened, outcome, pass, settle, setup, teardown } from "./test/harness.ts";

vi.mock("./core.ts", () => import("./test/fakeCore.ts"));

beforeEach(setup);
afterEach(teardown);

describe("opening", () => {
  test("loads the core, then opens one socket to the given URL", async () => {
    const { c, ws } = await connecting("ws://broker.test/v1/ws");
    expect(core.loads).toBe(1);
    expect(FakeSocket.all).toHaveLength(1);
    expect(ws.url).toBe("ws://broker.test/v1/ws");
    expect(c.connection).toBe("connecting");
  });

  test.each([
    ["https:", "app.example.com", "wss://app.example.com/v1/ws"],
    ["http:", "localhost:5173", "ws://localhost:5173/v1/ws"],
    ["tauri:", "localhost", "ws://localhost/v1/ws"],
  ])("a page on %s//%s talks to %s by default", async (protocol, host, want) => {
    vi.stubGlobal("location", { protocol, host });
    expect(Client.defaultURL()).toBe(want);
    await Client.open();
    expect(FakeSocket.last().url).toBe(want);
  });

  test("connection listeners hear the socket open, until they are removed", async () => {
    const { c, ws } = await connecting();
    const heard: string[] = [];
    const off = c.onConnection((s) => heard.push(s));
    ws.open();
    expect(c.connection).toBe("open");
    expect(heard).toEqual(["open"]);
    off();
    ws.drop(1006);
    expect(heard).toEqual(["open"]);
    expect(c.connection).toBe("offline");
  });
});

describe("requests", () => {
  test("go on the wire as protojson with ids that count up and no idempotency key", async () => {
    const { c, ws } = await opened();
    void c.request("unsubscribe", { streams: ["chat:p1"] });
    void c.request("chatSend", { project: "p1", text: "hi" });
    await settle();
    expect(ws.requests()).toEqual([
      { id: "q1", unsubscribe: { streams: ["chat:p1"] } },
      { id: "q2", chatSend: { project: "p1", text: "hi" } },
    ]);
  });

  test("made before the socket opens wait, then go out in order when it does", async () => {
    const { c, ws } = await connecting();
    const first = outcome(c.request("unsubscribe", { streams: ["a"] }));
    void c.request("unsubscribe", { streams: ["b"] });
    await settle();
    expect(ws.sent).toEqual([]);
    ws.open();
    expect(ws.requests().map((r) => r.id)).toEqual(["q1", "q2"]);
    ws.reply("q1");
    await settle();
    expect(first.settled).toBe(true);
    ws.open();
    expect(ws.sent).toHaveLength(2);
  });

  test("an ok response resolves its own request with the result, whatever the order", async () => {
    const { c, ws } = await opened();
    const a = outcome(c.request("unsubscribe", { streams: ["a"] }));
    const b = outcome(c.request("screenWatch", { run: "r1", on: true }));
    await settle();
    ws.reply("q2", { screenLive: { url: "wss://lk", token: "tok" } });
    await settle();
    expect(a.settled).toBe(false);
    expect(b.value?.result).toMatchObject({ case: "screenLive", value: { url: "wss://lk", token: "tok" } });
    ws.reply("q1");
    await settle();
    expect(a.value?.result.case).toBe("done");
    expect(a.value?.ok).toBe(true);
  });

  test("a refusal rejects with the broker's code and message", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.request("chatSend", { project: "p1", text: "hi" }));
    await settle();
    ws.refuse("q1", { code: "not_found", message: "No such project" });
    await settle();
    expect(r.error).toBeInstanceOf(RequestError);
    expect(r.error).toMatchObject({ code: "not_found", message: "No such project" });
  });

  test.each([
    [undefined, "internal", "Request failed"],
    [{}, "", ""],
    [{ code: "denied" }, "denied", ""],
  ])("a refusal with error %j rejects as code %j and message %j", async (error, code, message) => {
    const { c, ws } = await opened();
    const r = outcome(c.request("chatSend", { project: "p1", text: "hi" }));
    await settle();
    ws.refuse("q1", error);
    await settle();
    expect(r.error).toMatchObject({ code, message });
  });

  test("a response nobody waits for, or a second one for the same id, changes nothing", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.request("unsubscribe", { streams: ["a"] }));
    await settle();
    ws.reply("q99");
    await settle();
    expect(r.settled).toBe(false);
    ws.reply("q1");
    ws.refuse("q1", { code: "late", message: "late" });
    await settle();
    expect(r.error).toBeUndefined();
    expect(r.value?.ok).toBe(true);
  });

  test("a response with fields this build does not know still resolves", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.request("unsubscribe", { streams: ["a"] }));
    await settle();
    ws.frame({ res: { id: "q1", ok: true, done: {}, fromTheFuture: { x: 1 } }, extra: "x".repeat(200_000) });
    await settle();
    expect(r.value?.ok).toBe(true);
  });

  test("no answer in 30 seconds rejects as unavailable, and a late answer is ignored", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.request("unsubscribe", { streams: ["a"] }));
    await pass(29_999);
    expect(r.settled).toBe(false);
    await pass(1);
    expect(r.error).toBeInstanceOf(RequestError);
    expect(r.error).toMatchObject({ code: "unavailable", message: "The broker didn't answer" });
    ws.reply("q1");
    await settle();
    expect(r.value).toBeUndefined();
  });

  test("an answer in time stops the timeout", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.request("unsubscribe", { streams: ["a"] }));
    await settle();
    ws.reply("q1");
    await pass(60_000);
    expect(r.error).toBeUndefined();
    expect(r.value?.ok).toBe(true);
  });

  test("losing the connection rejects every request in flight as unavailable", async () => {
    const { c, ws } = await opened();
    const a = outcome(c.request("unsubscribe", { streams: ["a"] }));
    const b = outcome(c.request("unsubscribe", { streams: ["b"] }));
    await settle();
    ws.drop(1006);
    await settle();
    for (const r of [a, b]) {
      expect(r.error).toBeInstanceOf(RequestError);
      expect(r.error).toMatchObject({ code: "unavailable", message: "Lost the connection" });
    }
  });

  test("closing the client rejects what is in flight and opens no new socket", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.request("unsubscribe", { streams: ["a"] }));
    await settle();
    c.close();
    await pass(120_000);
    expect(r.error).toMatchObject({ code: "unavailable" });
    expect(FakeSocket.all).toEqual([ws]);
  });
});

describe("call", () => {
  test("returns the value of the result case it expects", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.call("screenWatch", { run: "r1", on: true }, "screenLive"));
    await settle();
    ws.reply("q1", { screenLive: { url: "wss://lk", token: "tok", room: "r" } });
    await settle();
    expect(r.value).toMatchObject({ url: "wss://lk", token: "tok", room: "r" });
  });

  test("a computer's Finish setup list decodes, and a broker from before it sends none", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.call("machineList", {}, "machines"));
    await settle();
    const command = "sudo loginctl enable-linger deploy";
    ws.reply("q1", {
      machines: {
        machines: [
          {
            id: "m1",
            name: "linux-01",
            setup: [{ key: "linger", title: "It stops when you log out", command }],
          },
          { id: "m2", name: "old-box" },
        ],
      },
    });
    await settle();
    const [m1, m2] = r.value?.machines ?? [];
    expect(m1?.setup).toEqual([
      expect.objectContaining({ key: "linger", title: "It stops when you log out", text: "", command }),
    ]);
    expect(m2?.setup).toEqual([]);
  });

  test("a result of another case is an internal error that names both", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.call("projectList", {}, "projects"));
    await settle();
    ws.reply("q1", { done: {} });
    await settle();
    expect(r.error).toBeInstanceOf(RequestError);
    expect(r.error).toMatchObject({ code: "internal", message: "Expected projects, got done" });
  });

  test("an ok response with no result at all is refused the same way", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.call("projectList", {}, "projects"));
    await settle();
    ws.frame({ res: { id: "q1", ok: true } });
    await settle();
    expect(r.error).toMatchObject({ code: "internal", message: "Expected projects, got undefined" });
  });

  test("a refusal passes through with the broker's code", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.call("projectList", {}, "projects"));
    await settle();
    ws.refuse("q1", { code: "unauthenticated", message: "Sign in" });
    await settle();
    expect(r.error).toMatchObject({ code: "unauthenticated", message: "Sign in" });
  });
});

describe("pageSteps", () => {
  test("asks for the steps after where the core stands, folds the page and says the thread changed", async () => {
    const { c, ws } = await opened();
    core.after = 200;
    const changed: string[] = [];
    c.onChange((s) => changed.push(s));
    const r = outcome(c.pageSteps("t1"));
    await settle();
    expect(ws.requests()).toEqual([{ id: "q1", threadSteps: { thread: "t1", after: 200, limit: 200 } }]);
    ws.reply("q1", {
      steps: { steps: [{ index: 201, kind: "computer", label: "Click (1, 2)", screenshotBlob: "b" }] },
    });
    await settle();
    expect(r.settled).toBe(true);
    expect(core.pages).toHaveLength(1);
    expect(core.pages[0]?.thread).toBe("t1");
    expect(JSON.parse(core.pages[0]?.page ?? "")).toEqual({
      steps: [{ index: 201, kind: "computer", label: "Click (1, 2)", screenshotBlob: "b" }],
    });
    expect(changed).toEqual(["thread:t1"]);
  });

  test("a refusal folds nothing", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.pageSteps("gone"));
    await settle();
    ws.refuse("q1", { code: "not_found", message: "no such thread" });
    await settle();
    expect(r.error).toMatchObject({ code: "not_found" });
    expect(core.pages).toEqual([]);
  });
});

describe("frames that are not what the client expects", () => {
  test.each([
    ["text that is not JSON", "not json"],
    ["an empty frame", ""],
    ["a truncated frame", '{"res":{"id":"q1","ok":tr'],
    ["a number", "123"],
    ["a string", '"q1"'],
    ["an array", "[]"],
    ["an empty object", "{}"],
    ["a null response", '{"res":null}'],
    ["a null event", '{"event":null}'],
    ["an event of no known kind", '{"event":{"somethingNew":{"a":1}}}'],
    ["an oversized unknown event", JSON.stringify({ event: { blob: "x".repeat(1_000_000) } })],
  ])("%s is ignored: nothing settles, nothing is folded, the socket stays up", async (_, text) => {
    const { c, ws } = await opened();
    const changed: string[] = [];
    c.onChange((s) => changed.push(s));
    const r = outcome(c.request("unsubscribe", { streams: ["a"] }));
    await settle();
    expect(() => ws.text(text)).not.toThrow();
    await settle();
    expect(r.settled).toBe(false);
    expect(core.ingested).toEqual([]);
    expect(changed).toEqual([]);
    expect(c.connection).toBe("open");
    ws.reply("q1");
    await settle();
    expect(r.value?.ok).toBe(true);
  });
});
