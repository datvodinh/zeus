import type { RemoteCodec, RemoteState } from "@app/client";
import { MachineSchema } from "@app/protocol";
import { create } from "@bufbuild/protobuf";
import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { FakeClient } from "../../../test/fakeClient.ts";
import { renderScreen } from "../../../test/render.tsx";
import { RemotePage } from "./RemotePage.tsx";

let decodes: string[] = [];
beforeEach(() => {
  localStorage.clear();
  decodes = ["video/H264", "video/H265"];
  vi.stubGlobal("RTCRtpReceiver", {
    getCapabilities: () => ({ codecs: decodes.map((mimeType) => ({ mimeType })) }),
  });
});
afterEach(() => vi.unstubAllGlobals());

/** The page over a faked view that is live in what it is asked for; `opened` is each codec it was. */
async function show(codecs: string[], noPicture = false, phase = "live") {
  const opened: RemoteCodec[] = [];
  const machine = create(MachineSchema, {
    id: "m1",
    name: "Studio",
    online: true,
    screen: { remote: { state: "ready", driver: "none", codecs } },
  });
  const client = new FakeClient().on("machineList", () => ({
    case: "machines",
    value: { machines: [machine] },
  }));
  const state = (codec: RemoteCodec) => {
    opened.push(codec);
    const fellBack = codec === "hevc" && noPicture;
    return {
      phase,
      stream: null,
      codec: fellBack ? "h264" : codec,
      fps: 60,
      fellBack,
    } as RemoteState;
  };
  const openRemote = (_: string, changed: (s: RemoteState) => void, first: RemoteCodec) => {
    return { state: state(first), use: (c: RemoteCodec) => act(() => changed(state(c))), close: () => {} };
  };
  renderScreen(<RemotePage machine="m1" />, { client: Object.assign(client, { openRemote }), wide: true });
  const user = userEvent.setup();
  if (phase === "live") await user.click(await screen.findByTestId("remote-more"));
  else await vi.waitFor(() => expect(opened).toHaveLength(1));
  return { opened, user };
}

test("it opens in H.264, the menu switches the codec, and the pick is kept for the machine", async () => {
  const { opened, user } = await show(["h264", "hevc"]);
  expect(screen.getByTestId("remote-codec-h264").getAttribute("aria-checked")).toBe("true");
  await user.click(screen.getByTestId("remote-codec-hevc"));
  expect(opened).toEqual(["h264", "hevc"]);
  expect(screen.getByTestId("remote-status").textContent).toBe("Watching · 60 fps · HEVC");
  expect(localStorage.getItem("remote-codec:m1")).toBe("hevc");
});

test("a machine opens in the codec picked for it before", async () => {
  localStorage.setItem("remote-codec:m1", "hevc");
  const { opened } = await show(["h264", "hevc"]);
  expect(opened).toEqual(["hevc"]);
});

test("HEVC that showed nothing is not opened again next time", async () => {
  localStorage.setItem("remote-codec:m1", "hevc");
  await show(["h264", "hevc"], true);
  expect(screen.getByTestId("remote-codec-h264").getAttribute("aria-checked")).toBe("true");
  expect(localStorage.getItem("remote-codec:m1")).toBe("h264");
});

test("a machine that shows nothing in H.264 either keeps its HEVC pick: it may only be locked", async () => {
  localStorage.setItem("remote-codec:m1", "hevc");
  await show(["h264", "hevc"], true, "connecting");
  expect(localStorage.getItem("remote-codec:m1")).toBe("hevc");
});

test.each([
  ["the machine encodes only H.264", ["h264"], ["video/H264", "video/H265"]],
  ["the browser decodes only H.264", ["h264", "hevc"], ["video/H264"]],
])("no codec to pick when %s", async (_, codecs, browser) => {
  decodes = browser;
  await show(codecs);
  screen.getByTestId("remote-sound");
  expect(screen.queryByTestId("remote-codec-h264")).toBeNull();
});
