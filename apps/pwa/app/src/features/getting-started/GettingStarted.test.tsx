import type { AuthState } from "@app/client";
import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";
import { AuthContext } from "../../hooks/useAuth.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, wrapper } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { GettingStarted } from "./GettingStarted.tsx";

interface World {
  passkeys?: number;
  app?: boolean;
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
      value: { app: w.app ?? false, repositories: [], owners: [] },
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

const card = () => screen.findByTestId("getting-started");
const item = (key: string) => screen.getByTestId(`gs-${key}`);

describe("GettingStarted", () => {
  test("a new owner sees five items with the claim done, each undone one with its action", async () => {
    show();
    expect((await card()).textContent).toContain("Getting Started · 1 of 5");
    expect(item("claim").dataset.done).toBe("true");
    for (const k of ["passkey", "computer", "github", "project"]) expect(item(k).dataset.done).toBe("false");
    expect(item("project").dataset.waits).toBe("true");
  });

  test("the passkey item opens Settings > Accounts, the computer item Add a Machine, the project item New Project", async () => {
    const { onNewProject } = show();
    await card();
    await userEvent.click(item("passkey"));
    expect(location.pathname).toBe("/settings/accounts");
    await userEvent.click(item("computer"));
    expect(location.pathname).toBe("/machines/new");
    await userEvent.click(item("project"));
    expect(onNewProject).toHaveBeenCalledTimes(1);
  });

  test("the GitHub App item shows the command whoever runs the broker runs, with Copy", async () => {
    show();
    await card();
    expect(screen.queryByTestId("github-app-command")).toBeNull();
    await userEvent.click(item("github"));
    const box = screen.getByTestId("github-app-command");
    expect(box.textContent).toContain("mise run configure --github-app");
    expect(within(box).getByRole("button", { name: "Copy" })).toBeTruthy();
  });

  test("items tick as they happen: a computer approved, then the App found after the broker restarts", async () => {
    const client = new FakeClient();
    let app = false;
    client.on("repositoryList", () => ({
      case: "repositories",
      value: { app, repositories: [], owners: [] },
    }));
    show({ client, passkeys: 1 });
    expect((await card()).textContent).toContain("2 of 5");
    client.fleet = fleetView({ machines: [machineVm()] });
    act(() => client.emit("fleet"));
    await waitFor(() => expect(screen.getByTestId("getting-started").textContent).toContain("3 of 5"));
    app = true;
    act(() => client.setConnection("offline"));
    act(() => client.setConnection("open"));
    await waitFor(() => expect(screen.getByTestId("getting-started").textContent).toContain("4 of 5"));
    expect(item("project").dataset.waits).toBe("false");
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
    const first = show({ passkeys: 1, computers: 1, app: true, projects: 1 });
    expect((await card()).textContent).toContain("5 of 5");
    first.unmount();
    show({ passkeys: 1, computers: 1, app: true, projects: 1 });
    await act(async () => {});
    expect(screen.queryByTestId("getting-started")).toBeNull();
  });

  test("nothing shows until the broker says whether it has a GitHub App", async () => {
    const client = new FakeClient();
    let answer: (() => void) | undefined;
    client.on(
      "repositoryList",
      () =>
        new Promise((r) => {
          answer = () => r({ case: "repositories", value: { app: false, repositories: [], owners: [] } });
        }),
    );
    show({ client });
    await act(async () => {});
    expect(screen.queryByTestId("getting-started")).toBeNull();
    act(() => answer?.());
    await card();
  });
});
