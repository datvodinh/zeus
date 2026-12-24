import type { AuthState } from "@app/client";
import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test, vi } from "vitest";
import { AuthContext } from "../../hooks/useAuth.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, wrapper } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { GettingStarted } from "./GettingStarted.tsx";

interface World {
  passkeys?: number;
  app?: boolean;
  repositories?: number;
  computers?: number;
  projects?: number;
  client?: FakeClient;
}

const owner = (passkeys: number): { auth: AuthState; refresh: () => Promise<void> } => ({
  auth: {
    setup: false,
    signedIn: true,
    name: "Dana",
    passkeys,
    providers: { email: true, github: false, apple: false },
  },
  refresh: async () => {},
});

function show(w: World = {}) {
  const client = w.client ?? new FakeClient();
  if (!w.client) {
    client.on("repositoryList", () => ({
      case: "repositories",
      value: {
        app: w.app ?? false,
        repositories: Array.from({ length: w.repositories ?? 0 }, (_, i) => ({
          name: `acme/r${i}`,
          private: true,
          takenBy: "",
        })),
        owners: [],
      },
    }));
    client.fleet = fleetView({
      machines: Array.from({ length: w.computers ?? 0 }, (_, i) => machineVm({ id: `m${i}` })),
    });
  }
  const { Wrap } = wrapper({
    client,
    projects: Array.from({ length: w.projects ?? 0 }, (_, i) => project({ id: `p${i}` })),
  });
  const onNewProject = vi.fn();
  const session = owner(w.passkeys ?? 0);
  const ui = (
    <Wrap>
      <AuthContext.Provider value={session}>
        <GettingStarted onNewProject={onNewProject} />
      </AuthContext.Provider>
    </Wrap>
  );
  const r = render(ui);
  return { client, onNewProject, rerender: () => r.rerender(ui), unmount: r.unmount };
}

const stubStatus = (body: unknown) =>
  vi.stubGlobal("fetch", () => Promise.resolve(new Response(JSON.stringify(body), { status: 200 })));

afterEach(() => vi.unstubAllGlobals());

const card = () => screen.findByTestId("getting-started");
const item = (key: string) => screen.getByTestId(`gs-${key}`);

describe("GettingStarted", () => {
  test("the passkey item opens Settings, Accounts, the machine item Add a Machine, the project item New Project", async () => {
    const { onNewProject } = show();
    await card();
    await userEvent.click(item("passkey"));
    expect(location.pathname).toBe("/settings/accounts");
    await userEvent.click(item("computer"));
    expect(location.pathname).toBe("/machines/new");
    await userEvent.click(item("project"));
    expect(onNewProject).toHaveBeenCalledTimes(1);
  });

  test("the GitHub App item shows the command as a fallback, with Copy", async () => {
    show();
    await card();
    expect(screen.queryByTestId("github-app-command")).toBeNull();
    await userEvent.click(item("github"));
    const box = screen.getByTestId("github-app-command");
    expect(box.textContent).toContain("mise run configure --github-app");
    expect(within(box).getByRole("button", { name: "Copy" })).toBeTruthy();
  });

  test("the owner of a broker with no App creates it from the item", async () => {
    stubStatus({ configured: false, install_url: "", installations: 0 });
    show();
    await card();
    await userEvent.click(item("github"));
    expect(await screen.findByTestId("create-github-app")).toBeTruthy();
  });

  test("an App that reaches no repository is not done, and offers GitHub's install page", async () => {
    stubStatus({
      configured: true,
      install_url: "https://github.com/apps/x/installations/new",
      installations: 0,
    });
    show({ app: true, repositories: 0 });
    await card();
    expect(item("github").getAttribute("data-done")).toBe("false");
    await userEvent.click(item("github"));
    expect((await screen.findByTestId("install-github-app")).getAttribute("href")).toBe(
      "https://github.com/apps/x/installations/new",
    );
  });

  test("an App that reaches a repository is done", async () => {
    show({ app: true, repositories: 2 });
    await card();
    expect(item("github").getAttribute("data-done")).toBe("true");
  });

  test("dismissed, it is gone and stays gone", async () => {
    const first = show();
    await userEvent.click(within(await card()).getByRole("button", { name: "Dismiss" }));
    expect(screen.queryByTestId("getting-started")).toBeNull();
    first.unmount();
    show();
    await act(async () => {});
    expect(screen.queryByTestId("getting-started")).toBeNull();
  });

  test("with every item done it shows ticked once, then not on the next visit", async () => {
    const first = show({ passkeys: 1, computers: 1, app: true, repositories: 1, projects: 1 });
    await card();
    const keys = ["claim", "passkey", "computer", "github", "project"];
    expect(keys.map((k) => item(k).getAttribute("data-done"))).toEqual(Array(5).fill("true"));
    first.unmount();
    show({ passkeys: 1, computers: 1, app: true, repositories: 1, projects: 1 });
    await act(async () => {});
    expect(screen.queryByTestId("getting-started")).toBeNull();
  });
});
