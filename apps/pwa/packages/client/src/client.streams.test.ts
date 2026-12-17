import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { core } from "./test/fakeCore.ts";
import { FakeSocket } from "./test/fakeSocket.ts";
import { connecting, opened, pass, settle, setup, teardown } from "./test/harness.ts";

vi.mock("./core.ts", () => import("./test/fakeCore.ts"));

beforeEach(setup);
afterEach(teardown);

const authState = (signedIn: boolean) =>
  vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ signedIn }) }));

describe("reconnecting", () => {
  test("a close with 4401 means signed out: no new socket is opened", async () => {
    const { c, ws } = await opened();
    ws.drop(4401);
    await pass(60000);
    expect(c.connection).toBe("signed_out");
    expect(FakeSocket.all).toHaveLength(1);
  });

  test("the backoff doubles with every failed try, up to 15 seconds, and starts over once a socket opens", async () => {
    vi.stubGlobal("fetch", authState(true));
    const { ws } = await opened();
    ws.drop(1006);
    const waits = [300, 600, 1200, 2400, 4800, 9600, 15000, 15000];
    const tryNo = async (i: number): Promise<void> => {
      const wait = waits[i];
      if (wait === undefined) return;
      await pass(wait - 1);
      expect(FakeSocket.all).toHaveLength(i + 1);
      await pass(1);
      expect(FakeSocket.all).toHaveLength(i + 2);
      if (i < waits.length - 1) FakeSocket.last().drop(1006);
      return tryNo(i + 1);
    };
    await tryNo(0);
    FakeSocket.last().open();
    FakeSocket.last().drop(1006);
    await pass(300);
    expect(FakeSocket.all).toHaveLength(waits.length + 2);
  });

  test("a session that ended while offline becomes signed out instead of a new socket", async () => {
    vi.stubGlobal("fetch", authState(false));
    const { c, ws } = await opened();
    ws.drop(1006);
    await pass(300);
    expect(c.connection).toBe("signed_out");
    expect(FakeSocket.all).toHaveLength(1);
  });

  test("a closed client does not reconnect", async () => {
    vi.stubGlobal("fetch", authState(true));
    const { c } = await opened();
    c.close();
    await pass(60000);
    expect(FakeSocket.all).toHaveLength(1);
  });
});

describe("stream events", () => {
  test("a duplicate the core drops tells nobody", async () => {
    const { c, ws } = await opened();
    core.ingest = () => null;
    const heard: string[] = [];
    c.onChange((s) => heard.push(s));
    ws.event({ streamEvent: { stream: "chat:p1", kind: "message.posted" } });
    expect(heard).toEqual([]);
  });

  test("project.changed reloads the project list and never reaches the core", async () => {
    const { c, ws } = await opened();
    const heard: string[] = [];
    c.onChange((s) => heard.push(s));
    ws.event({ streamEvent: { stream: "fleet", kind: "project.changed" } });
    expect(heard).toEqual(["projects"]);
    expect(core.ingested).toEqual([]);
  });

  test("project.removed is folded, refreshes the list and the Inbox, and names the project once it is news", async () => {
    const { c, ws } = await opened();
    const heard: string[] = [];
    const gone: string[] = [];
    c.onChange((s) => heard.push(s));
    const off = c.onRemoved((p) => gone.push(p));
    c.watch(["projects"]);
    const old = { stream: "projects", kind: "project.removed", id: "p:p0", projectRemoved: { id: "p0" } };
    ws.event({ streamEvent: old });
    expect(gone).toEqual([]);
    ws.reply(ws.of("subscribe")[0]?.id ?? "");
    await settle();
    heard.length = 0;
    const removed = { stream: "projects", kind: "project.removed", id: "p:p1", projectRemoved: { id: "p1" } };
    ws.event({ streamEvent: removed });
    expect(core.ingested).toHaveLength(2);
    expect(heard).toEqual(["projects", "inbox"]);
    expect(gone).toEqual(["p1"]);
    core.ingest = () => null;
    ws.event({ streamEvent: removed });
    expect(gone).toEqual(["p1"]);
    off();
  });
});

describe("watching streams", () => {
  test("a second watcher of the same stream does not subscribe again", async () => {
    const { c, ws } = await opened();
    c.watch(["chat:p1"]);
    c.watch(["chat:p1", "thread:t1"]);
    expect(ws.of("subscribe").map((r) => r.subscribe)).toEqual([
      { streams: [{ stream: "chat:p1" }] },
      { streams: [{ stream: "thread:t1" }] },
    ]);
  });

  test("watching before the socket opens subscribes once it does", async () => {
    const { c, ws } = await connecting();
    c.watch(["inbox"]);
    expect(ws.sent).toEqual([]);
    ws.open();
    expect(ws.of("subscribe")).toHaveLength(1);
  });

  test("a reconnect subscribes again to everything still watched", async () => {
    vi.stubGlobal("fetch", authState(true));
    const { c, ws } = await opened();
    c.watch(["chat:p1"]);
    const release = c.watch(["inbox"]);
    release();
    ws.drop(1006);
    await pass(300);
    const next = FakeSocket.last();
    next.open();
    expect(next.of("subscribe").map((r) => r.subscribe)).toEqual([{ streams: [{ stream: "chat:p1" }] }]);
  });

  test("the last release unsubscribes after 30 seconds, not before", async () => {
    const { c, ws } = await opened();
    const one = c.watch(["chat:p1"]);
    const two = c.watch(["chat:p1"]);
    one();
    await pass(30000);
    expect(ws.of("unsubscribe")).toEqual([]);
    two();
    await pass(29999);
    expect(ws.of("unsubscribe")).toEqual([]);
    await pass(1);
    expect(ws.of("unsubscribe").map((r) => r.unsubscribe)).toEqual([{ streams: ["chat:p1"] }]);
  });

  test("a stream watched again within the grace period stays subscribed", async () => {
    const { c, ws } = await opened();
    c.watch(["chat:p1"])();
    await pass(1000);
    c.watch(["chat:p1"]);
    await pass(60000);
    expect(ws.of("unsubscribe")).toEqual([]);
  });
});
