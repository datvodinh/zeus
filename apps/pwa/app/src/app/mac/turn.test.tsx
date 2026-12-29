import { act, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, test } from "vitest";
import { navigate, usePath } from "../../lib/router.ts";
import { credential, machine } from "../../test/controlKit.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { settingsClient } from "../../test/settingsKit.ts";
import { fleetView, inboxView, loginVm, machineVm } from "../../test/vm.ts";
import { MacShell } from "./MacShell.tsx";

function AtPath() {
  return <MacShell path={usePath()} onNewProject={() => {}} />;
}

const at = (id: string) => screen.getByTestId(id);
const mark = () => at("places").querySelector<HTMLElement>(".lit")?.style.getPropertyValue("--n");
const goes = (path: string) => act(() => navigate(path));
const side = () => {
  const lists = [...at("sidebar").querySelectorAll(".slist:not(.away)")].filter((l) => !l.closest(".goes"));
  return lists.map((l) => l.getAttribute("aria-label"));
};

beforeEach(() => {
  sessionStorage.clear();
  window.innerWidth = 1440;
  Element.prototype.animate = () => ({}) as Animation;
});
afterEach(() => {
  Reflect.deleteProperty(Element.prototype, "animate");
});

function show(path: string) {
  history.replaceState(null, "", path);
  const client = settingsClient();
  client.inbox = inboxView({ logins: [loginVm()] });
  client.fleet = fleetView({ machines: [machineVm({ id: "m1", harnesses: ["claude-code"] })] });
  client.on("machineList", () => ({ case: "machines", value: { machines: [machine({ id: "m1" })] } }));
  client.on("agentList", () => ({ case: "agents", value: { agents: [] } }));
  client.on("credentialList", () => ({ case: "credentials", value: { credentials: [credential()] } }));
  renderScreen(<AtPath />, { client, wide: true, projects: [project({ id: "p1", name: "Site" })] });
  return client;
}

test("a list goes away with what is in it, and stands for no other place after that", async () => {
  show("/inbox");
  expect(side()).toEqual(["Inbox"]);
  goes("/machines");
  expect([at("mac-window").dataset.moving, at("mac-window").dataset.side, side()]).toEqual([
    "turn",
    "none",
    ["Inbox"],
  ]);
  await waitFor(() => expect(side()).toEqual([]));
  expect(at("mac-window").dataset.moving).toBeUndefined();
  goes("/p/p1");
  expect(side()).toEqual(["Projects"]);
});

test("a pane goes out with what it had in it, and the button beside it stays where both places have one", async () => {
  show("/p/p1/threads");
  goes("/inbox");
  expect(within(at("pane")).getByTestId("overview")).toBeTruthy();
  expect(at("pane").hasAttribute("inert")).toBe(true);
  expect(screen.queryByTestId("open-threads")).toBeNull();
  await waitFor(() => expect(screen.queryByTestId("pane")).toBeNull());
});

test("the mark in the strip goes to the icon of the open place", () => {
  show("/p/p1");
  const places = ["/inbox", "/schedules", "/machines", "/machines/agents", "/machines/connections", "/p/p1"];
  const seen = places.map((path) => {
    goes(path);
    return mark();
  });
  expect(seen).toEqual(["1", "2", "3", "4", "5", "0"]);
});

test("the agents are there in the first picture once they were read", async () => {
  show("/machines/agents");
  const rows = (await screen.findAllByTestId("agent-row")).length;
  goes("/p/p1");
  await waitFor(() => expect(screen.queryByTestId("agent-row")).toBeNull());
  goes("/machines/agents");
  expect(screen.getAllByTestId("agent-row")).toHaveLength(rows);
  expect(at("agent-detail").textContent).not.toBe("");
});
