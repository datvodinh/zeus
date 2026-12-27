import { RemoteInputSchema } from "@app/protocol";
import { fromBinary } from "@bufbuild/protobuf";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { FakeChannel, FakePeer } from "../test/fakePeer.ts";
import type { FakeSocket } from "../test/fakeSocket.ts";
import { opened, pass, settle, setup, teardown } from "../test/harness.ts";

vi.mock("../core.ts", () => import("../test/fakeCore.ts"));

let codecs = ["video/H264"];
beforeEach(() => {
  setup();
  FakePeer.all = [];
  codecs = ["video/H264"];
  vi.stubGlobal("RTCPeerConnection", FakePeer);
  vi.stubGlobal("RTCRtpReceiver", {
    getCapabilities: () => ({ codecs: codecs.map((mimeType) => ({ mimeType })) }),
  });
});
afterEach(() => {
  vi.unstubAllGlobals();
  teardown();
});

const watches = (ws: FakeSocket) => ws.of("remoteWatch").map((r) => r.remoteWatch as { on?: boolean });
const answerWatch = async (ws: FakeSocket, n = 0, codec = "h264") => {
  const turn = { urls: ["turn:media:3478"], username: "u", credential: "p" };
  ws.reply(ws.of("remoteWatch")[n]?.id ?? "", {
    screenLive: { session: "s1", machine: "m1", offer: "offer", codec, iceServers: [turn] },
  });
  await settle();
};
const peer = () => FakePeer.all.at(-1) as FakePeer;
const read = (ch: FakeChannel) => ch.sent.map((b) => fromBinary(RemoteInputSchema, b));

async function live(codec: "h264" | "hevc" = "h264") {
  const { c, ws } = await opened();
  const v = c.openRemote("m1", () => {}, codec);
  await settle();
  await answerWatch(ws, 0, codec);
  peer().connect();
  peer().frames = 1;
  await pass(500);
  return { c, ws, v };
}

async function driving(codec: "h264" | "hevc" = "h264") {
  const r = await live(codec);
  const took = r.v.take();
  await settle();
  r.ws.reply(r.ws.of("screenControl")[0]?.id ?? "");
  await took;
  return r;
}

test("opening in HEVC offers the codecs the browser has, answers with the TURN credentials it got, and is live with the first picture", async () => {
  codecs.push("video/H265");
  const { c, ws } = await opened();
  const v = c.openRemote("m1", () => {}, "hevc");
  await settle();
  expect(watches(ws)).toEqual([{ machine: "m1", on: true, codecs: ["hevc", "h264"] }]);
  await answerWatch(ws);
  expect(peer().offer).toBe("offer");
  expect(peer().config).toMatchObject({ iceServers: [{ urls: ["turn:media:3478"], username: "u" }] });
  expect(ws.of("remoteAnswer")[0]?.remoteAnswer).toEqual({ session: "s1", sdp: "answer" });
  peer().connect();
  await pass(1000);
  expect(v.state.phase).toBe("connecting");
  peer().frames = 3;
  await pass(500);
  expect(v.state).toMatchObject({ phase: "live", fps: 60, codec: "h264", driving: false });
});

test("no picture in 10 seconds fails for its ports and leaves; opening again connects afresh", async () => {
  const { c, ws } = await opened();
  const v = c.openRemote("m1", () => {});
  await settle();
  await answerWatch(ws);
  peer().connect();
  await pass(10_000);
  expect(v.state).toMatchObject({ phase: "failed", reason: "ports", stream: null });
  expect(peer().closed).toBe(true);
  expect(watches(ws)[1]?.on).toBeFalsy();
  ws.reply(ws.of("remoteWatch")[1]?.id ?? "");
  v.open();
  await settle();
  expect(watches(ws)[2]?.on).toBe(true);
  expect(v.state.phase).toBe("connecting");
});

test.each([
  [{ code: "unavailable", message: "no media", reason: "media" }, "media"],
  [{ code: "conflict", message: "turn it on first" }, "off"],
])("a refusal is its reason: %o", async (error, reason) => {
  const { c, ws } = await opened();
  const v = c.openRemote("m1", () => {});
  await settle();
  ws.refuse(ws.of("remoteWatch")[0]?.id ?? "", error);
  await settle();
  expect(v.state).toMatchObject({ phase: "failed", reason, message: error.message });
});

test("a view closed before its answer leaves after it, and the next view opens only then", async () => {
  const { c, ws } = await opened();
  const first = c.openRemote("m1", () => {});
  await settle();
  first.close();
  c.openRemote("m1", () => {});
  await settle();
  expect(watches(ws)).toHaveLength(1);
  await answerWatch(ws);
  expect(FakePeer.all).toHaveLength(0);
  ws.reply(ws.of("remoteWatch")[1]?.id ?? "");
  await settle();
  expect(watches(ws).map((w) => !!w.on)).toEqual([true, false, true]);
});

test("input goes only while you drive: moves on their own channel, the rest in order, a click after its place", async () => {
  const { v, ws } = await live();
  v.controls.keyDown("KeyA");
  expect(peer().input.sent).toEqual([]);
  const took = v.take();
  await settle();
  expect(ws.of("screenControl")[0]?.screenControl).toEqual({ desktop: "remote:m1", takeOver: true });
  ws.reply(ws.of("screenControl")[0]?.id ?? "");
  await took;
  v.controls.move(0.5, 2);
  v.controls.press("left");
  expect(read(peer().moves)).toMatchObject([{ op: "move", x: 32768, y: 65535 }]);
  expect(read(peer().input)).toMatchObject([
    { op: "move", x: 32768, y: 65535 },
    { op: "button_down", button: "left" },
  ]);
  // A connection that is behind drops moves, never a button.
  peer().moves.bufferedAmount = peer().input.bufferedAmount = 100_000;
  v.controls.move(0, 0);
  v.controls.lift("left");
  expect(peer().moves.sent).toHaveLength(1);
  expect(read(peer().input).slice(2)).toMatchObject([{ op: "move", x: 0, y: 0 }, { op: "button_up" }]);
});

test("a connection that ends while live is opened again, and you no longer drive", async () => {
  const { v, ws } = await driving();
  peer().input.fire("close");
  await settle();
  expect(v.state).toMatchObject({ phase: "connecting", driving: false });
  expect(watches(ws)).toHaveLength(2);
});

test("a socket that comes back opens the remote desktop again", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ signedIn: true }) })),
  );
  const { v, ws } = await driving();
  ws.drop(1006);
  expect(v.state).toMatchObject({ phase: "connecting", driving: false });
  await pass(300);
  const { FakeSocket } = await import("../test/fakeSocket.ts");
  const next = FakeSocket.last();
  next.open();
  await settle();
  expect(watches(next)).toHaveLength(1);
});

test("pictures that stop coming are said to have stopped, until the next one", async () => {
  const { v } = await live();
  await pass(5500);
  expect(v.state).toMatchObject({ phase: "live", stalled: true });
  peer().frames++;
  await pass(500);
  expect(v.state.stalled).toBe(false);
});

test("with no codec named it opens in H.264, also where the browser decodes HEVC", async () => {
  codecs.push("video/H265");
  const { ws } = await live();
  expect(watches(ws)).toEqual([{ machine: "m1", on: true, codecs: ["h264"] }]);
});

test("a session another app starts again before there is a picture is followed, a few times", async () => {
  const { c, ws } = await opened();
  const v = c.openRemote("m1", () => {});
  await settle();
  await answerWatch(ws);
  ws.refuse(ws.of("remoteAnswer")[0]?.id ?? "", { code: "not_found", message: "no such session" });
  await settle();
  expect(v.state.phase).toBe("connecting");
  const startedAgain = async (n: number) => {
    expect(watches(ws).filter((w) => w.on)).toHaveLength(n + 1);
    await answerWatch(ws, n);
    peer().connect();
    peer().input.fire("close");
    await settle();
  };
  await startedAgain(1);
  await startedAgain(2);
  await startedAgain(3);
  expect(v.state).toMatchObject({ phase: "failed", reason: "ports" });
});

test("another codec opens it again in that one, and a connection that ends comes back in it", async () => {
  codecs.push("video/H265");
  const { v, ws } = await driving("hevc");
  v.use("hevc");
  await settle();
  expect(watches(ws)).toHaveLength(1);
  v.use("h264");
  await settle();
  expect(v.state).toMatchObject({ phase: "connecting", driving: false });
  expect(watches(ws)[1]).toEqual({ machine: "m1", on: true, codecs: ["h264"] });
  await answerWatch(ws, 1);
  peer().connect();
  peer().frames = 1;
  await pass(500);
  peer().input.fire("close");
  await settle();
  expect(watches(ws)[2]).toEqual({ machine: "m1", on: true, codecs: ["h264"] });
  v.use("hevc");
  await answerWatch(ws, 2);
  expect(watches(ws)[3]).toEqual({ machine: "m1", on: true, codecs: ["hevc", "h264"] });
});

test("HEVC taken back while the video is in H.264 for another app is said to the broker", async () => {
  codecs.push("video/H265");
  const { c, ws } = await opened();
  const v = c.openRemote("m1", () => {}, "hevc");
  await settle();
  await answerWatch(ws, 0, "h264");
  peer().connect();
  v.use("h264");
  await settle();
  expect(watches(ws)[1]).toEqual({ machine: "m1", on: true, codecs: ["h264"] });
});

test("connected in HEVC with no picture, it opens in H.264; with none in that either, it fails", async () => {
  codecs.push("video/H265");
  const { c, ws } = await opened();
  const v = c.openRemote("m1", () => {}, "hevc");
  await settle();
  await answerWatch(ws, 0, "hevc");
  peer().connect();
  peer().connectionState = "connected";
  await pass(10_000);
  expect(v.state).toMatchObject({ phase: "connecting", fellBack: true });
  expect(watches(ws)[1]).toEqual({ machine: "m1", on: true, codecs: ["h264"] });
  await answerWatch(ws, 1);
  peer().connect();
  peer().connectionState = "connected";
  await pass(10_000);
  expect(v.state).toMatchObject({ phase: "failed", reason: "ports" });
});
