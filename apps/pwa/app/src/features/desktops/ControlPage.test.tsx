import { RequestError } from "@app/client";
import { act, cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { desktopVm, fleetView, machineVm } from "../../test/vm.ts";
import { ControlPage } from "./ControlPage.tsx";

const real = desktopVm({ id: "host:m1", kind: "host", standing: true, title: "Real screen", driver: "you" });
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

function show(d = real, wide = true, client = new FakeClient(), m = studio) {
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
  await waitFor(() => expect(controls(client)).toEqual([{ desktop: "host:m1", takeOver: true }]));
  expect(screen.getByTestId("title").textContent).toBe("Studio");
});

test("wide, a click on the picture is sent by desktop, and Hand Back gives it back and returns to its page", async () => {
  const { client, user } = show();
  fireEvent.click(screen.getByTestId("live-screen"), { clientX: 0, clientY: 0 });
  expect(inputs(client)[0]).toMatchObject({ desktop: "host:m1", action: "click" });
  await user.click(screen.getByTestId("hand-back"));
  await waitFor(() => expect(location.pathname).toBe("/machines/m1/desktops/host%3Am1"));
  expect(controls(client).at(-1)).toEqual({ desktop: "host:m1", takeOver: false });
});

test("leaving the page any other way hands back", async () => {
  const { client } = show();
  await waitFor(() => expect(controls(client)).toHaveLength(1));
  cleanup();
  expect(controls(client).at(-1)).toEqual({ desktop: "host:m1", takeOver: false });
});

test("a hidden tab starts the broker's hand-back; coming back while still driving takes it again", async () => {
  const { client } = show();
  await waitFor(() => expect(controls(client)).toHaveLength(1));
  hide("hidden");
  expect(controls(client).at(-1)).toEqual({ desktop: "host:m1", background: true });
  hide("visible");
  await waitFor(() => expect(controls(client).at(-1)).toEqual({ desktop: "host:m1", takeOver: true }));
});

test("coming back after the broker handed back leaves the view", async () => {
  const { client } = show(desktopVm({ ...real, driver: "none" }));
  await waitFor(() => expect(controls(client)).toHaveLength(1));
  hide("hidden");
  hide("visible");
  expect(location.pathname).toBe("/machines/m1/desktops/host%3Am1");
});

test("a lost computer shows Lost with Try Again, which takes it again", async () => {
  const client = new FakeClient();
  const { user } = show(real, true, client);
  await waitFor(() => expect(controls(client)).toHaveLength(1));
  act(() => {
    client.fleet = fleetView({ machines: [machineVm({ ...studio, online: false })], desktops: [real] });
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

test("keys, clicks, right clicks and scrolls on the picture are sent by desktop", () => {
  const { client } = show();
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
    { desktop: "host:m1", action: "type", text: "a", dy: 0, button: "" },
    { desktop: "host:m1", action: "key", text: "Enter", dy: 0, button: "" },
    { desktop: "host:m1", action: "click", text: "", dy: 0, button: "" },
    { desktop: "host:m1", action: "click", text: "", dy: 0, button: "right" },
    { desktop: "host:m1", action: "scroll", text: "", dy: 3, button: "" },
  ]);
});

test("an agent's own desktop is only watched: the view takes nothing, and Back only leaves", async () => {
  const agent = desktopVm({ id: "run:r1", run: "r1", thread: "t1", title: "Fix login", driver: "agent" });
  const client = new FakeClient();
  client.fleet = fleetView({ machines: [studio], desktops: [agent] });
  renderScreen(<ControlPage machine="m1" desktop="run:r1" />, { client, wide: true });
  expect(screen.queryByTestId("live-screen")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Back" }));
  await waitFor(() => expect(location.pathname).toBe("/machines/m1/desktops/run%3Ar1"));
  expect(controls(client)).toEqual([]);
  expect(inputs(client)).toEqual([]);
});

test("on a phone the trackpad moves the cursor and taps click where it is; the status names who waits", () => {
  const agentDesk = desktopVm({ ...real, thread: "t1", driverHarness: "claude-code" });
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
  const { client, user } = show(real, false);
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
  const { client, user } = show(real, false);
  await user.click(screen.getByTestId("control-more"));
  await user.click(screen.getByTestId("control-right-click"));
  expect(inputs(client).at(-1)).toMatchObject({ action: "click", button: "right", x: 640, y: 400 });
});

test("Full Screen lays the picture over the page with its own rail, and Exit brings the page back", async () => {
  const { user } = show(real, false);
  await user.click(screen.getByTestId("control-full"));
  expect(screen.getByTestId("control-fullscreen")).toBeTruthy();
  await user.click(screen.getByTestId("control-full-exit"));
  expect(screen.queryByTestId("control-fullscreen")).toBeNull();
  expect(screen.getByTestId("trackpad")).toBeTruthy();
});
