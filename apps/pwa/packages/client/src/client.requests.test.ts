import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { Client, RequestError } from "./client.ts";
import { core } from "./test/fakeCore.ts";
import { FakeSocket } from "./test/fakeSocket.ts";
import { connecting, opened, outcome, pass, settle, setup, teardown } from "./test/harness.ts";

vi.mock("./core.ts", () => import("./test/fakeCore.ts"));

beforeEach(setup);
afterEach(teardown);

describe("opening", () => {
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

  test("no answer in 30 seconds rejects as unavailable, and a late answer is ignored", async () => {
    const { c, ws } = await opened();
    const r = outcome(c.request("unsubscribe", { streams: ["a"] }));
    await pass(29_999);
    expect(r.settled).toBe(false);
    await pass(1);
    expect(r.error).toBeInstanceOf(RequestError);
    expect(r.error).toMatchObject({ code: "unavailable", message: "The server didn't answer in 30 seconds" });
    ws.reply("q1");
    await settle();
    expect(r.value).toBeUndefined();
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
