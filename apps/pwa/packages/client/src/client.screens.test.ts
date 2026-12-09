import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import type { ScreenFrame } from "./client.ts";
import { opened, pass, settle, setup, teardown } from "./test/harness.ts";

vi.mock("./core.ts", () => import("./test/fakeCore.ts"));

type Handler = (arg: unknown) => void;
const rooms: FakeRoom[] = [];
const live = { connect: (): Promise<void> => Promise.resolve() };

class FakeRoom {
  handlers = new Map<string, Handler>();
  joined: [string, string] | null = null;
  left = false;
  constructor() {
    rooms.push(this);
  }
  on(event: string, f: Handler) {
    this.handlers.set(event, f);
  }
  connect(url: string, token: string): Promise<void> {
    this.joined = [url, token];
    return live.connect();
  }
  disconnect(): Promise<void> {
    this.left = true;
    return Promise.resolve();
  }
}

vi.mock("livekit-client", () => ({
  Room: FakeRoom,
  RoomEvent: { TrackSubscribed: "trackSubscribed", Disconnected: "disconnected" },
  Track: { Kind: { Video: "video", Audio: "audio" } },
}));

class FakeMediaStream {
  constructor(public tracks: unknown[]) {}
}

beforeEach(() => {
  setup();
  rooms.length = 0;
  live.connect = () => Promise.resolve();
  vi.stubGlobal("MediaStream", FakeMediaStream);
});
afterEach(teardown);

const jpeg = (run: string, frame = "1") => ({
  screenFrame: { run, jpeg: "AAAA", width: 800, height: 600, frame },
});
const videoTrack = { kind: "video", mediaStreamTrack: { getSettings: () => ({ width: 1280, height: 720 }) } };

describe("frames over the socket", () => {
  test("the first watcher asks the broker for the screen; a frame reaches every watcher of that run", async () => {
    const { c, ws } = await opened();
    const a: ScreenFrame[] = [];
    const b: ScreenFrame[] = [];
    c.watchScreen("r1", (f) => a.push(f));
    c.watchScreen("r1", (f) => b.push(f));
    expect(ws.of("screenWatch").map((r) => r.screenWatch)).toEqual([{ run: "r1", on: true }]);
    ws.event(jpeg("r1", "7"));
    ws.event(jpeg("r2"));
    const want = { run: "r1", url: "data:image/jpeg;base64,AAAA", width: 800, height: 600, frame: 7 };
    expect(a).toEqual([want]);
    expect(b).toEqual([want]);
  });

  test("a frame without a picture is dropped, and missing sizes count as zero", async () => {
    const { c, ws } = await opened();
    const got: ScreenFrame[] = [];
    c.watchScreen("r1", (f) => got.push(f));
    ws.event({ screenFrame: { run: "r1" } });
    expect(got).toEqual([]);
    ws.event({ screenFrame: { run: "r1", jpeg: "QQ" } });
    expect(got).toEqual([{ run: "r1", url: "data:image/jpeg;base64,QQ", width: 0, height: 0, frame: 0 }]);
  });

  test("the last watcher leaving stops the screen after a second, unless another view took over", async () => {
    const { c, ws } = await opened();
    const one = c.watchScreen("r1", () => {});
    const two = c.watchScreen("r1", () => {});
    one();
    await pass(5000);
    expect(ws.of("screenWatch")).toHaveLength(1);
    two();
    await pass(500);
    const again = c.watchScreen("r1", () => {});
    await pass(5000);
    expect(ws.of("screenWatch").filter((r) => (r.screenWatch as { on?: boolean }).on !== true)).toEqual([]);
    again();
    await pass(1000);
    expect(ws.of("screenWatch").at(-1)?.screenWatch).toEqual({ run: "r1" });
  });

  test("a reconnect asks again for every screen still watched", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ signedIn: true }) })),
    );
    const { c, ws } = await opened();
    c.watchScreen("r1", () => {});
    ws.drop(1006);
    await pass(300);
    const { FakeSocket } = await import("./test/fakeSocket.ts");
    const next = FakeSocket.last();
    next.open();
    expect(next.of("screenWatch").map((r) => r.screenWatch)).toEqual([{ run: "r1", on: true }]);
  });
});

async function watchLive() {
  const { c, ws } = await opened();
  const got: ScreenFrame[] = [];
  const release = c.watchScreen("r1", (f) => got.push(f));
  ws.reply(ws.of("screenWatch")[0]?.id ?? "", { screenLive: { url: "wss://live.test", token: "tok" } });
  await settle();
  await settle();
  const room = rooms.at(-1);
  if (!room) throw new Error("no room was joined");
  return { c, ws, got, release, room };
}

describe("live video", () => {
  test("a screenLive answer joins the room with its token", async () => {
    const { room } = await watchLive();
    expect(room.joined).toEqual(["wss://live.test", "tok"]);
  });

  test("a video track becomes the frame, later watchers get it at once, and JPEG frames are ignored", async () => {
    const { c, ws, got, room } = await watchLive();
    room.handlers.get("trackSubscribed")?.({ kind: "audio" });
    expect(got).toEqual([]);
    room.handlers.get("trackSubscribed")?.(videoTrack);
    expect(got).toHaveLength(1);
    expect(got[0]).toMatchObject({ run: "r1", url: "", width: 1280, height: 720, frame: 0 });
    expect(got[0]?.video).toBeInstanceOf(FakeMediaStream);
    const late: ScreenFrame[] = [];
    c.watchScreen("r1", (f) => late.push(f));
    expect(late).toEqual(got);
    ws.event(jpeg("r1"));
    expect(got).toHaveLength(1);
  });

  test("no video within 10 seconds leaves the room and asks for frames over the socket", async () => {
    const { ws, room } = await watchLive();
    await pass(9999);
    expect(room.left).toBe(false);
    await pass(1);
    expect(room.left).toBe(true);
    expect(ws.of("screenWatch").at(-1)?.screenWatch).toEqual({ run: "r1", on: true, frames: true });
  });

  test("video that arrived in time cancels the fallback", async () => {
    const { ws, room } = await watchLive();
    room.handlers.get("trackSubscribed")?.(videoTrack);
    await pass(20000);
    expect(room.left).toBe(false);
    expect(ws.of("screenWatch")).toHaveLength(1);
  });

  test("a room that disconnects falls back to frames", async () => {
    const { ws, room } = await watchLive();
    room.handlers.get("disconnected")?.(undefined);
    expect(room.left).toBe(true);
    expect(ws.of("screenWatch").at(-1)?.screenWatch).toEqual({ run: "r1", on: true, frames: true });
  });

  test("a room that cannot be joined falls back to frames", async () => {
    live.connect = () => Promise.reject(new Error("refused"));
    const { ws, room } = await watchLive();
    expect(room.left).toBe(true);
    expect(ws.of("screenWatch").at(-1)?.screenWatch).toEqual({ run: "r1", on: true, frames: true });
  });

  test("the last watcher leaving also leaves the room", async () => {
    const { ws, release, room } = await watchLive();
    release();
    await pass(1000);
    expect(room.left).toBe(true);
    expect(ws.of("screenWatch").at(-1)?.screenWatch).toEqual({ run: "r1" });
  });

  test("a screenLive answer that comes after the watcher left joins nothing", async () => {
    const { c, ws } = await opened();
    c.watchScreen("r1", () => {})();
    ws.reply(ws.of("screenWatch")[0]?.id ?? "", { screenLive: { url: "wss://live.test", token: "tok" } });
    await settle();
    await settle();
    expect(rooms).toEqual([]);
  });
});
