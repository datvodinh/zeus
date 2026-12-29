import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test } from "vitest";
import { navigate, usePath } from "../../lib/router.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { settingsClient } from "../../test/settingsKit.ts";
import { MacShell } from "./MacShell.tsx";

beforeEach(() => {
  localStorage.clear();
  window.innerWidth = 1440;
});

const at = (id: string) => screen.getByTestId(id);
const buttons = (of: string) =>
  within(at(of))
    .getAllByRole("button")
    .map((b) => b.dataset.testid);

const names = () => [...document.querySelectorAll(".rail .tab-name")].map((n) => n.textContent);

function AtPath() {
  return <MacShell path={usePath()} onNewProject={() => {}} />;
}

test("the button that hides the projects ends their title, and then the strip itself brings them back", async () => {
  history.replaceState(null, "", "/p/p1");
  renderScreen(<AtPath />, {
    client: settingsClient(),
    wide: true,
    projects: [project({ id: "p1", name: "Site" })],
  });
  expect(buttons("side-projects")).toEqual(["new-project", "hide-sidebar"]);
  expect(buttons("places")).toEqual(["side-account"]);
  const places = () =>
    within(at("places"))
      .getAllByRole("link")
      .map((a) => a.dataset.testid);
  const before = places();
  expect([at("side-inbox").title, names()]).toEqual(["Inbox", []]);

  await userEvent.click(at("hide-sidebar"));
  expect(buttons("places")).toEqual(["show-sidebar", "side-account"]);
  expect(places()).toEqual(before);
  const tabs = ["Projects", "Inbox", "Agenda", "Machines", "Agents", "Keys"];
  expect([at("side-inbox").title, names()]).toEqual(["", [...tabs, "Show Sidebar (Ctrl Alt S)", "Settings"]]);
  await waitFor(() => expect(document.activeElement).toBe(at("show-sidebar")));

  await userEvent.keyboard("{Enter}");
  expect(buttons("places")).toEqual(["side-account"]);
  await waitFor(() => expect(document.activeElement).toBe(at("hide-sidebar")));

  await userEvent.keyboard("{Enter}");
  act(() => navigate("/schedules"));
  expect([buttons("places"), names()]).toEqual([["side-account"], [...tabs, "Settings"]]);
});
