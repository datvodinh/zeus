import type { Item } from "@app/client";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { toolItem } from "../../test/feedItems.ts";
import { renderScreen } from "../../test/render.tsx";
import { desktopVm, fleetView, machineVm, threadView } from "../../test/vm.ts";
import { DesktopPage, latestCalls } from "./DesktopPage.tsx";

afterEach(() => history.replaceState(null, "", "/"));

const studio = machineVm({ id: "m1", name: "Studio", desktops: true, host: true, hostOn: true });
const real = (o: Parameters<typeof desktopVm>[0] = {}) =>
  desktopVm({ id: "host:m1", kind: "host", standing: true, title: "Real screen", ...o });

function show(d = real(), m = studio, client = new FakeClient()) {
  client.fleet = fleetView({ machines: [m], desktops: [d] });
  renderScreen(<DesktopPage machine="m1" id={d.id} />, { client });
  return { client, user: userEvent.setup() };
}

test("the page says who drives the desktop and on which computer, over its picture", () => {
  const { client } = show();
  expect(screen.getByTestId("title").textContent).toBe("Real screen");
  expect(screen.getByTestId("desktop-driver").textContent).toBe("Nobody · ready · Studio");
  expect(client.desktops()).toEqual(["host:m1 full"]);
});

test("an off real screen offers Open, which shows it", async () => {
  const { client, user } = show(real({ state: "off" }));
  expect(screen.queryByTestId("desktop-control")).toBeNull();
  await user.click(screen.getByTestId("desktop-open"));
  expect(client.sentOf("desktopOpen")).toEqual([{ machine: "m1", kind: "host" }]);
});

test("a booting real screen's Control waits", () => {
  show(real({ state: "booting" }));
  expect(screen.getByTestId<HTMLButtonElement>("desktop-control").disabled).toBe(true);
});

test("Control on a free real screen opens the Control view at once", async () => {
  const { user } = show();
  await user.click(screen.getByTestId("desktop-control"));
  expect(location.pathname).toBe("/machines/m1/desktops/host%3Am1/control");
});

test("taking the real screen from an agent asks first, naming the thread that waits", async () => {
  const d = real({
    run: "r1",
    thread: "t1",
    threadTitle: "Fix login",
    driver: "agent",
    driverHarness: "claude-code",
  });
  const { user } = show(d);
  await user.click(screen.getByTestId("desktop-control"));
  const ask = screen.getByRole("dialog", { name: "Take control from Claude Code?" });
  expect(ask.textContent).toContain("Fix login waits until you hand back");
  expect(location.pathname).toBe("/");
  await user.click(within(ask).getByTestId("take-control"));
  expect(location.pathname).toBe("/machines/m1/desktops/host%3Am1/control");
});

test("an agent's own desktop is only watched: no Control and no Open", () => {
  show(desktopVm({ id: "run:r1", run: "r1", thread: "t1", title: "Fix login", driver: "agent" }));
  expect(screen.getByTestId("open-thread")).toBeTruthy();
  expect(screen.queryByTestId("desktop-control")).toBeNull();
  expect(screen.queryByTestId("desktop-open")).toBeNull();
});

test("a desktop with a thread leads with Open Thread and shows its latest calls as one line", async () => {
  const client = new FakeClient();
  const steps: Item[] = [
    toolItem({ id: "a", title: "old" }),
    { type: "agent", id: "x", tsMs: 0, text: "hi" },
  ];
  for (const n of ["one", "two"]) steps.push(toolItem({ id: n, title: n }));
  client.threads.set("t1", threadView({ items: steps }));
  const { user } = show(
    desktopVm({ id: "run:r1", run: "r1", thread: "t1", title: "Fix login" }),
    studio,
    client,
  );
  const line = within(screen.getByTestId("desktop-steps")).getByTestId("calls-line");
  expect(line.dataset.calls).toBe("one two");
  await user.click(screen.getByTestId("open-thread"));
  expect(location.pathname).toBe("/t/t1");
});

test("the locked real screen offers Turn On, which asks with the passkey sheet", async () => {
  const { user, client } = show(real(), machineVm({ ...studio, hostOn: false }));
  expect(client.desktops()).toEqual([]);
  await user.click(screen.getByTestId("desktop-turn-on"));
  expect(screen.getByRole("dialog", { name: "Turn on the real screen of Studio?" })).toBeTruthy();
});

test("the latest calls are the last run that has a call; a feed without one has none", () => {
  const items: Item[] = [
    toolItem({ id: "a" }),
    { type: "agent", id: "x", tsMs: 0, text: "hi" },
    toolItem({ id: "b" }),
    toolItem({ id: "c" }),
    { type: "thought", id: "th", tsMs: 0, text: "hm" },
    { type: "agent", id: "y", tsMs: 0, text: "so" },
    { type: "thought", id: "th2", tsMs: 0, text: "hm" },
  ];
  expect(latestCalls(items)?.entries.map((e) => e.id)).toEqual(["b", "c", "th"]);
  expect(latestCalls([])).toBeUndefined();
});
