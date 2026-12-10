import type { Item } from "@app/client";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { toolItem } from "../../test/feedItems.ts";
import { renderScreen } from "../../test/render.tsx";
import { desktopVm, fleetView, machineVm, threadView } from "../../test/vm.ts";
import { DesktopPage, latestSteps } from "./DesktopPage.tsx";

afterEach(() => history.replaceState(null, "", "/"));

const studio = machineVm({ id: "m1", name: "Studio", desktops: true, host: true });

function show(
  d = desktopVm({ id: "sandbox:m1", standing: true, title: "Sandbox" }),
  m = studio,
  client = new FakeClient(),
) {
  client.fleet = fleetView({ machines: [m], desktops: [d] });
  renderScreen(<DesktopPage machine="m1" id={d.id} />, { client });
  return { client, user: userEvent.setup() };
}

test("the page says who drives the desktop and on which computer, over its picture", () => {
  const { client } = show();
  expect(screen.getByTestId("title").textContent).toBe("Sandbox");
  expect(screen.getByTestId("desktop-driver").textContent).toBe("Nobody · ready · Studio");
  expect(client.desktops()).toEqual(["sandbox:m1 full"]);
});

test("an off standing desktop offers Open, which boots it", async () => {
  const { client, user } = show(
    desktopVm({ id: "sandbox:m1", standing: true, state: "off", title: "Sandbox" }),
  );
  expect(screen.queryByTestId("desktop-control")).toBeNull();
  await user.click(screen.getByTestId("desktop-open"));
  expect(client.sentOf("desktopOpen")).toEqual([{ machine: "m1", kind: "sandbox" }]);
});

test("a booting desktop's Control waits", () => {
  show(desktopVm({ id: "sandbox:m1", state: "booting", title: "Sandbox" }));
  expect(screen.getByTestId<HTMLButtonElement>("desktop-control").disabled).toBe(true);
});

test("Control on a free desktop opens the Control view at once", async () => {
  const { user } = show();
  await user.click(screen.getByTestId("desktop-control"));
  expect(location.pathname).toBe("/machines/m1/desktops/sandbox%3Am1/control");
});

test("taking a desktop from an agent asks first, naming the thread that waits", async () => {
  const d = desktopVm({
    id: "run:r1",
    run: "r1",
    thread: "t1",
    threadTitle: "Fix login",
    title: "Fix login",
    driver: "agent",
    driverHarness: "claude-code",
  });
  const { user } = show(d);
  await user.click(screen.getByTestId("desktop-control"));
  const ask = screen.getByRole("dialog", { name: "Take control from Claude Code?" });
  expect(ask.textContent).toContain("Fix login waits until you hand back");
  expect(location.pathname).toBe("/");
  await user.click(within(ask).getByTestId("take-control"));
  expect(location.pathname).toBe("/machines/m1/desktops/run%3Ar1/control");
});

test("a desktop with a thread leads with Open Thread and shows its latest steps", async () => {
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
  expect(screen.getByTestId("desktop-steps").textContent).toContain("one");
  expect(screen.getByTestId("desktop-steps").textContent).not.toContain("old");
  await user.click(screen.getByTestId("open-thread"));
  expect(location.pathname).toBe("/t/t1");
});

test("the locked real screen offers Turn On, which asks with the passkey sheet", async () => {
  const { user, client } = show(
    desktopVm({ id: "host:m1", kind: "host", standing: true, title: "Real screen" }),
  );
  expect(client.desktops()).toEqual([]);
  await user.click(screen.getByTestId("desktop-turn-on"));
  expect(screen.getByRole("dialog", { name: "Turn on the real screen of Studio?" })).toBeTruthy();
});

test("the latest steps are the last run of tool calls, at most six", () => {
  const tools = Array.from({ length: 8 }, (_, i) => toolItem({ id: `t${i}` }));
  expect(latestSteps(tools).map((t) => t.id)).toEqual(["t2", "t3", "t4", "t5", "t6", "t7"]);
  expect(latestSteps([])).toEqual([]);
});
