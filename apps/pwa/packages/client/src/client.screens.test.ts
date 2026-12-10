import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import type { ScreenFrame } from "./client.ts";
import { opened, pass, settle, setup, teardown } from "./test/harness.ts";

vi.mock("./core.ts", () => import("./test/fakeCore.ts"));

beforeEach(setup);
afterEach(teardown);

const jpeg = (run: string, frame = "1") => ({
  screenFrame: { run, jpeg: "AAAA", width: 800, height: 600, frame },
});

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

describe("no live video", () => {
  test("a watch asks for the screen once and never joins anything else, even if the broker answers screenLive", async () => {
    const { c, ws } = await opened();
    const got: ScreenFrame[] = [];
    c.watchScreen("r1", (f) => got.push(f));
    ws.reply(ws.of("screenWatch")[0]?.id ?? "", { screenLive: { url: "wss://live.test", token: "tok" } });
    await settle();
    await pass(10000);
    expect(ws.of("screenWatch").map((r) => r.screenWatch)).toEqual([{ run: "r1", on: true }]);
    ws.event(jpeg("r1"));
    expect(got).toHaveLength(1);
    expect(got[0]).not.toHaveProperty("video");
  });
});

const thumb = (desktop: string, run = "") => ({
  screenFrame: { run, desktop, jpeg: "TT", width: 320, height: 200, frame: "2", thumb: true },
});
const full = (desktop: string, run = "") => ({
  screenFrame: { run, desktop, jpeg: "FF", width: 1280, height: 800, frame: "3" },
});

describe("desktops", () => {
  test("tiles of one desktop share one thumbnail watch, by the desktop's id", async () => {
    const { c, ws } = await opened();
    const a: ScreenFrame[] = [];
    const b: ScreenFrame[] = [];
    c.watchDesktop("sandbox:m1", { thumb: true }, (f) => a.push(f));
    c.watchDesktop("sandbox:m1", { thumb: true }, (f) => b.push(f));
    expect(ws.of("screenWatch").map((r) => r.screenWatch)).toEqual([
      { desktop: "sandbox:m1", on: true, thumb: true },
    ]);
    ws.event(thumb("sandbox:m1"));
    ws.event(thumb("host:m1"));
    const want = {
      run: "",
      url: "data:image/jpeg;base64,TT",
      width: 320,
      height: 200,
      frame: 2,
      desktop: "sandbox:m1",
      thumb: true,
    };
    expect(a).toEqual([want]);
    expect(b).toEqual([want]);
  });

  test("a full view of a desktop asks for frames, and thumbnails no longer reach it", async () => {
    const { c, ws } = await opened();
    const tile: ScreenFrame[] = [];
    const page: ScreenFrame[] = [];
    c.watchDesktop("sandbox:m1", { thumb: true }, (f) => tile.push(f));
    c.watchDesktop("sandbox:m1", {}, (f) => page.push(f));
    expect(ws.of("screenWatch").map((r) => r.screenWatch)).toEqual([
      { desktop: "sandbox:m1", on: true, thumb: true },
      { desktop: "sandbox:m1", on: true, frames: true },
    ]);
    ws.event(thumb("sandbox:m1"));
    ws.event(full("sandbox:m1"));
    expect(page.map((f) => f.url)).toEqual(["data:image/jpeg;base64,FF"]);
    expect(tile.map((f) => f.url)).toEqual(["data:image/jpeg;base64,TT", "data:image/jpeg;base64,FF"]);
  });

  test("leaving the full view goes back to thumbnails after a second, then to nothing", async () => {
    const { c, ws } = await opened();
    const tile = c.watchDesktop("host:m1", { thumb: true }, () => {});
    const page = c.watchDesktop("host:m1", {}, () => {});
    page();
    await pass(999);
    expect(ws.of("screenWatch")).toHaveLength(2);
    await pass(1);
    expect(ws.of("screenWatch").at(-1)?.screenWatch).toEqual({ desktop: "host:m1", on: true, thumb: true });
    tile();
    await pass(1000);
    expect(ws.of("screenWatch").at(-1)?.screenWatch).toEqual({ desktop: "host:m1" });
    expect(ws.of("screenWatch")).toHaveLength(4);
  });

  test("an agent's desktop is its run: the tile and the thread's screen are one watch", async () => {
    const { c, ws } = await opened();
    const tile: ScreenFrame[] = [];
    c.watchDesktop("run:r1", { thumb: true }, (f) => tile.push(f));
    c.watchScreen("r1", () => {});
    expect(ws.of("screenWatch").map((r) => r.screenWatch)).toEqual([
      { run: "r1", on: true, thumb: true },
      { run: "r1", on: true },
    ]);
    ws.event(full("run:r1", "r1"));
    expect(tile).toHaveLength(1);
  });

  test("a reconnect asks again for each desktop as it is watched", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ signedIn: true }) })),
    );
    const { c, ws } = await opened();
    c.watchDesktop("sandbox:m1", { thumb: true }, () => {});
    c.watchDesktop("host:m1", {}, () => {});
    ws.drop(1006);
    await pass(300);
    const { FakeSocket } = await import("./test/fakeSocket.ts");
    const next = FakeSocket.last();
    next.open();
    expect(next.of("screenWatch").map((r) => r.screenWatch)).toEqual([
      { desktop: "sandbox:m1", on: true, thumb: true },
      { desktop: "host:m1", on: true, frames: true },
    ]);
  });
});
