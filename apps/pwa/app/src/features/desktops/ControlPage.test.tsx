import { RequestError } from "@app/client";
import { act, cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { desktopVm, fleetView, machineVm, threadView, threadVm } from "../../test/vm.ts";
import { ControlPage } from "./ControlPage.tsx";

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

const sandbox = desktopVm({ id: "sandbox:m1", standing: true, title: "Sandbox", driver: "you" });
const studio = machineVm({ id: "m1", name: "Studio", desktops: true, host: true, hostOn: true });

beforeEach(() => {
  vi.stubGlobal(
    "fetch",
    vi.fn(() =>
      Promise.resolve({
        ok: true,
        json: () => Promise.resolve({ none: true }),
        text: () => Promise.resolve(""),
      }),
    ),
  );
});
afterEach(() => {
  vi.unstubAllGlobals();
  history.replaceState(null, "", "/");
  Object.defineProperty(document, "visibilityState", { value: "visible", configurable: true });
});

function show(d = sandbox, wide = true, client = new FakeClient(), m = studio) {
  client.fleet = fleetView({ machines: [m], desktops: [d] });
  renderScreen(<ControlPage machine="m1" desktop={d.id} />, { client, wide });
  return { client, user: userEvent.setup() };
}

const controls = (c: FakeClient) => c.sentOf("screenControl");
const inputs = (c: FakeClient) => c.sentOf("screenInput");

function hide(state: "hidden" | "visible") {
  Object.defineProperty(document, "visibilityState", { value: state, configurable: true });
  act(() => {
    document.dispatchEvent(new Event("visibilitychange"));
  });
}

test("opening the view takes the desktop by its id", async () => {
  const { client } = show();
  await waitFor(() => expect(controls(client)).toEqual([{ desktop: "sandbox:m1", takeOver: true }]));
  expect(screen.getByTestId("title").textContent).toBe("Studio");
});

test("wide, a click on the picture is sent by desktop, and Hand Back gives it back and returns to its page", async () => {
  const { client, user } = show();
  fireEvent.click(screen.getByTestId("live-screen"), { clientX: 0, clientY: 0 });
  expect(inputs(client)[0]).toMatchObject({ desktop: "sandbox:m1", action: "click" });
  await user.click(screen.getByTestId("hand-back"));
  await waitFor(() => expect(location.pathname).toBe("/machines/m1/desktops/sandbox%3Am1"));
  expect(controls(client).at(-1)).toEqual({ desktop: "sandbox:m1", takeOver: false });
});

test("leaving the page any other way hands back", async () => {
  const { client } = show();
  await waitFor(() => expect(controls(client)).toHaveLength(1));
  cleanup();
  expect(controls(client).at(-1)).toEqual({ desktop: "sandbox:m1", takeOver: false });
});

test("a hidden tab starts the broker's hand-back; coming back while still driving takes it again", async () => {
  const { client } = show();
  await waitFor(() => expect(controls(client)).toHaveLength(1));
  hide("hidden");
  expect(controls(client).at(-1)).toEqual({ desktop: "sandbox:m1", background: true });
  hide("visible");
  await waitFor(() => expect(controls(client).at(-1)).toEqual({ desktop: "sandbox:m1", takeOver: true }));
});

test("coming back after the broker handed back leaves the view", async () => {
  const { client } = show(desktopVm({ ...sandbox, driver: "none" }));
  await waitFor(() => expect(controls(client)).toHaveLength(1));
  hide("hidden");
  hide("visible");
  expect(location.pathname).toBe("/machines/m1/desktops/sandbox%3Am1");
});

test("a lost computer shows Lost with Try Again, which takes it again", async () => {
  const client = new FakeClient();
  const { user } = show(sandbox, true, client);
  await waitFor(() => expect(controls(client)).toHaveLength(1));
  act(() => {
    client.fleet = fleetView({ machines: [machineVm({ ...studio, online: false })], desktops: [sandbox] });
    client.emit("fleet");
  });
  expect((await screen.findByTestId("control-lost")).textContent).toContain("Lost Studio");
  await user.click(screen.getByTestId("control-retry"));
  await waitFor(() => expect(controls(client)).toHaveLength(2));
});

test("the real screen steps up with the passkey before control, then sends again", async () => {
  const client = new FakeClient();
  let n = 0;
  client.on("screenControl", () => {
    if (n++ === 0) throw new RequestError("forbidden", "confirm with your passkey", "passkey");
    return undefined;
  });
  show(desktopVm({ id: "host:m1", kind: "host", title: "Real screen", driver: "you" }), true, client);
  await waitFor(() => expect(controls(client)).toHaveLength(2));
  expect(vi.mocked(fetch).mock.calls.map((c) => c[0])).toContain("/v1/auth/stepup/begin");
});

test("a refused real screen leaves the view with the broker's words", async () => {
  const client = new FakeClient().fail("screenControl", "unavailable", "the real screen is off");
  show(desktopVm({ id: "host:m1", kind: "host", title: "Real screen" }), true, client);
  await waitFor(() => expect(location.pathname).toBe("/machines/m1/desktops/host%3Am1"));
});

function takeover(client = new FakeClient()) {
  client.threads.set(
    "t1",
    threadView({
      thread: threadVm({ title: "Drive me" }),
      screen: { run: "r1", live: true, driving: "you", caption: "" },
    }),
  );
  renderScreen(
    <>
      <Toasts />
      <ControlPage thread="t1" />
    </>,
    { client, wide: true },
  );
  return client;
}

test("Take Over from a thread drives its run's screen and hands back to the thread", async () => {
  const client = takeover();
  expect(screen.getByTestId("title").textContent).toBe("Drive me");
  await waitFor(() => expect(controls(client)).toEqual([{ desktop: "run:r1", takeOver: true }]));
  expect(client.desktops()).toEqual(["run:r1 full"]);
  await userEvent.click(screen.getByTestId("hand-back"));
  await waitFor(() => expect(location.pathname).toBe("/t/t1"));
  expect(controls(client).at(-1)).toEqual({ desktop: "run:r1", takeOver: false });
});

test("a refused take over toasts why, and Hand Back still returns to the thread", async () => {
  const client = takeover(new FakeClient().fail("screenControl", "conflict", "Someone else drives"));
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Someone else drives"));
  await userEvent.click(screen.getByTestId("hand-back"));
  await waitFor(() => expect(location.pathname).toBe("/t/t1"));
  expect(client.sentOf("screenControl")).toHaveLength(2);
});

test("Pause pauses the thread, then hands the screen back", async () => {
  const client = takeover();
  await userEvent.click(screen.getByRole("button", { name: "Pause" }));
  await waitFor(() => expect(location.pathname).toBe("/t/t1"));
  expect(client.sentOf("threadAct")).toEqual([{ thread: "t1", action: "pause" }]);
  expect(controls(client).at(-1)).toEqual({ desktop: "run:r1", takeOver: false });
});

test("keys, clicks, right clicks and scrolls on the picture are sent by desktop", () => {
  const client = takeover();
  const live = screen.getByTestId("live-screen");
  fireEvent.keyDown(live, { key: "a" });
  fireEvent.keyDown(live, { key: "Enter" });
  fireEvent.click(live, { clientX: 10, clientY: 20 });
  fireEvent.contextMenu(live, { clientX: 10, clientY: 20 });
  fireEvent.wheel(live, { deltaY: 120 });
  const sent = inputs(client).map(({ desktop, action, text, dy, button }) => ({
    desktop,
    action,
    text,
    dy,
    button,
  }));
  expect(sent).toEqual([
    { desktop: "run:r1", action: "type", text: "a", dy: 0, button: "" },
    { desktop: "run:r1", action: "key", text: "Enter", dy: 0, button: "" },
    { desktop: "run:r1", action: "click", text: "", dy: 0, button: "" },
    { desktop: "run:r1", action: "click", text: "", dy: 0, button: "right" },
    { desktop: "run:r1", action: "scroll", text: "", dy: 3, button: "" },
  ]);
});

test("a thread with no screen takes nothing, and Back only leaves", async () => {
  const client = new FakeClient();
  client.threads.set("t1", threadView({ thread: threadVm(), screen: null }));
  renderScreen(<ControlPage thread="t1" />, { client, wide: true });
  await userEvent.click(screen.getByRole("button", { name: "Back" }));
  await waitFor(() => expect(location.pathname).toBe("/t/t1"));
  expect(client.sent).toEqual([]);
});

test("on a phone the trackpad moves the cursor and taps click where it is; the status names who waits", () => {
  const agentDesk = desktopVm({ ...sandbox, thread: "t1", driverHarness: "claude-code" });
  const { client } = show(agentDesk, false);
  expect(screen.getByTestId("control-status").textContent).toBe("You’re in control · Claude Code waits");
  const pad = screen.getByTestId("trackpad");
  pad.getBoundingClientRect = () => ({ width: 640, height: 300, left: 0, top: 0 }) as DOMRect;
  fireEvent.pointerDown(pad, { clientX: 100, clientY: 100 });
  fireEvent.pointerMove(pad, { clientX: 110, clientY: 95 });
  fireEvent.pointerUp(pad, { clientX: 110, clientY: 95 });
  expect(inputs(client).at(-1)).toMatchObject({ action: "move", x: 672, y: 384 });
  fireEvent.pointerDown(pad, { clientX: 50, clientY: 50 });
  fireEvent.pointerUp(pad, { clientX: 51, clientY: 50 });
  expect(inputs(client).at(-1)).toMatchObject({ action: "click", x: 672, y: 384 });
});

test("on a phone the key bar's held ctrl goes with the next key, then lets go", async () => {
  const { client, user } = show(sandbox, false);
  await user.click(screen.getByTestId("control-keyboard"));
  expect(screen.queryByTestId("trackpad")).toBeNull();
  await user.click(screen.getByTestId("key-ctrl"));
  expect(screen.getByTestId("control-status").textContent).toBe("You’re in control · ⌃ held");
  await user.type(screen.getByTestId("screen-keys"), "c");
  expect(inputs(client).at(-1)).toMatchObject({ action: "key", text: "c", mods: ["ctrl"] });
  await user.click(screen.getByTestId("key-esc"));
  expect(inputs(client).at(-1)).toMatchObject({ action: "key", text: "esc", mods: [] });
});

test("More's Right Click right-clicks at the cursor", async () => {
  const { client, user } = show(sandbox, false);
  await user.click(screen.getByTestId("control-more"));
  await user.click(screen.getByTestId("control-right-click"));
  expect(inputs(client).at(-1)).toMatchObject({ action: "click", button: "right", x: 640, y: 400 });
});

test("Full Screen lays the picture over the page with its own rail, and Exit brings the page back", async () => {
  const { user } = show(sandbox, false);
  await user.click(screen.getByTestId("control-full"));
  expect(screen.getByTestId("control-fullscreen")).toBeTruthy();
  await user.click(screen.getByTestId("control-full-exit"));
  expect(screen.queryByTestId("control-fullscreen")).toBeNull();
  expect(screen.getByTestId("trackpad")).toBeTruthy();
});
