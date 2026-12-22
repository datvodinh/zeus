import { type AuthState, authState, type Client } from "@app/client";
import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { settings } from "../test/settingsKit.ts";
import { approvalVm, fleetView, inboxView, loginVm, machineVm, questionVm } from "../test/vm.ts";
import { setWindowWidth } from "../test/window.ts";
import { App } from "./App.tsx";

const { openClient } = vi.hoisted(() => ({ openClient: vi.fn<() => Promise<Client>>() }));

vi.mock("@app/client", async (orig) => {
  const real = await orig<typeof import("@app/client")>();
  return { ...real, authState: vi.fn(), Client: { open: openClient } };
});

const authOf = (over: Partial<AuthState> = {}): AuthState => ({
  setup: false,
  signedIn: false,
  name: "Sam",
  providers: { email: true, github: false, apple: false },
  ...over,
});

interface World {
  auth?: Partial<AuthState>;
  onboarded?: boolean;
  projects?: { id: string; name: string }[];
  path?: string;
  wide?: boolean;
}

function start(w: World = {}) {
  const client = new FakeClient()
    .on("settingsGet", () => ({ case: "settings", value: settings({ onboarded: w.onboarded ?? true }) }))
    .on("projectList", (v: { archived?: boolean }) => ({
      case: "projects",
      value: {
        projects: v.archived
          ? []
          : (w.projects ?? [
              { id: "p1", name: "Site" },
              { id: "p2", name: "Billing" },
            ]),
      },
    }));
  vi.mocked(authState).mockResolvedValue(authOf({ signedIn: true, ...w.auth }));
  openClient.mockResolvedValue(client.asClient());
  history.replaceState(null, "", w.path ?? "/");
  setWindowWidth(w.wide ? 1200 : 390);
  const view = render(<App />);
  return { client, ...view };
}

/** The broker keeps what settingsSet sent, so settingsGet answers it after. */
function keepSettings(client: FakeClient) {
  client.on("settingsSet", (v) => {
    client.on("settingsGet", () => ({ case: "settings", value: v }));
    return undefined;
  });
}

beforeEach(() => {
  sessionStorage.clear();
  vi.mocked(authState).mockReset();
  openClient.mockReset();
});
afterEach(() => {
  vi.useRealTimers();
});

describe("signed out", () => {
  test("with the setup link it welcomes first, then email sign-in with a way back", async () => {
    start({ auth: { signedIn: false, setup: true }, path: "/#setup=tok-1" });
    expect(await screen.findByTestId("welcome")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Continue with Email" }));
    expect(screen.getByTestId("signin")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(screen.getByTestId("welcome")).toBeTruthy();
    expect(openClient).not.toHaveBeenCalled();
  });

  test("an owner link from the server opens Add a New Passkey, and the token is kept for the session", async () => {
    start({ auth: { signedIn: false }, path: "/#recover=link-1" });
    expect(await screen.findByTestId("recover")).toBeTruthy();
    expect(location.hash).toBe("");
    expect(sessionStorage.getItem("recover")).toBe("link-1");
  });

  test("a server that is set up goes straight to sign-in, with no Back", async () => {
    start({ auth: { signedIn: false } });
    expect(await screen.findByTestId("signin")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Back" })).toBeNull();
  });

  test("a sign-in that still needs the passkey asks for it, and then reads the session again", async () => {
    start({ auth: { signedIn: false, needPasskey: true } });
    expect(await screen.findByTestId("passkey")).toBeTruthy();
    expect(screen.queryByTestId("signin")).toBeNull();
  });

  test("while the session is unknown, and when reading it fails, nothing of the app is shown", async () => {
    vi.mocked(authState).mockRejectedValue(new Error("Service Unavailable"));
    render(<App />);
    await waitFor(() => expect(authState).toHaveBeenCalled());
    expect(screen.queryByTestId("signin")).toBeNull();
    expect(screen.queryByTestId("main")).toBeNull();
    expect(openClient).not.toHaveBeenCalled();
  });
});

describe("signed in on a phone", () => {
  test("opens the client once and lands on Projects with the tab bar", async () => {
    const { client } = start();
    expect(await screen.findByTestId("projects")).toBeTruthy();
    expect(openClient).toHaveBeenCalledTimes(1);
    expect(screen.getAllByTestId("project-card").map((c) => c.querySelector("b")?.textContent)).toEqual([
      "Site",
      "Billing",
    ]);
    expect(screen.getByRole("button", { name: "Projects" }).className).toContain("on");
    expect(client.sentOf("projectList")).toEqual([{}, { archived: true }]);
  });

  test.each([
    ["/inbox", "inbox-list"],
    ["/search", "project-search"],
    ["/schedules", "agenda"],
    ["/settings", "settings-phone"],
    ["/settings/advanced", "settings-advanced"],
    ["/machines/agents", "settings-agents"],
    ["/p/p1/files", "files-list"],
    ["/p/p1/artifacts", "artifacts-screen"],
    ["/p/p1/artifacts/q4-plan", "artifact-viewer"],
    ["/p/p1/pr/acme/site/7", "change"],
    ["/nowhere", "projects"],
  ])("the address %s shows the page with %s", async (path, testId) => {
    start({ path });
    expect(await screen.findByTestId(testId)).toBeTruthy();
  });

  test("the Inbox tab counts a step and its confirmation once, with sign-ins and questions", async () => {
    const { client } = start();
    await screen.findByTestId("projects");
    expect(within(screen.getByRole("button", { name: "Inbox" })).queryByText(/\d/)).toBeNull();
    client.inbox = inboxView({
      pending: [approvalVm({ question: "q2" }), approvalVm({ id: "a2" })],
      logins: [loginVm()],
      questions: [questionVm(), questionVm({ id: "q2", from: "policy" })],
    });
    act(() => client.emit("inbox"));
    await waitFor(() =>
      expect(screen.getByRole("button", { name: "Inbox" }).querySelector(".badge")?.textContent).toBe("4"),
    );
  });

  test("a lost connection says Reconnecting", async () => {
    const { client } = start();
    await screen.findByTestId("projects");
    act(() => client.setConnection("offline"));
    expect((await screen.findByTestId("offline")).textContent).toBe("Reconnecting…");
  });

  test("a connection that ends signed out reads the session again and returns to sign-in, closing the client", async () => {
    const { client } = start();
    await screen.findByTestId("projects");
    vi.mocked(authState).mockResolvedValue(authOf({ signedIn: false }));
    act(() => client.setConnection("signed_out"));
    expect(await screen.findByTestId("signin")).toBeTruthy();
    await waitFor(() => expect(client.closed).toBe(true));
  });

  test("activity on a chat, the inbox or the fleet reloads the project list once, shortly after", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const { client } = start();
    await screen.findByTestId("projects");
    act(() => {
      client.emit("chat:p1");
      client.emit("inbox");
      client.emit("fleet");
      client.emit("thread:t1");
    });
    // Each reload asks for the projects and for the archived ones.
    await act(() => vi.advanceTimersByTimeAsync(599));
    expect(client.sentOf("projectList")).toHaveLength(2);
    await act(() => vi.advanceTimersByTimeAsync(1));
    expect(client.sentOf("projectList")).toHaveLength(4);
    await act(() => vi.advanceTimersByTimeAsync(30000));
    expect(client.sentOf("projectList")).toHaveLength(6);
  });
});

describe("first run", () => {
  test("not onboarded and no project: Connect, Pair, then New Project; creating one finishes onboarding", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ providers: { github: false } }) })),
    );
    const { client } = start({ onboarded: false, projects: [] });
    client
      .on("repositoryList", () => ({
        case: "repositories",
        value: { app: true, repositories: [{ name: "acme/site" }] },
      }))
      .on("projectCreate", () => ({ case: "project", value: { project: { id: "p7" } } }));
    client.fleet = fleetView({ machines: [machineVm()] });
    expect(await screen.findByTestId("connect")).toBeTruthy();
    await userEvent.click(screen.getByTestId("continue"));
    expect(screen.getByTestId("pair")).toBeTruthy();
    await userEvent.click(screen.getByTestId("back"));
    expect(screen.getByTestId("connect")).toBeTruthy();
    await userEvent.click(screen.getByTestId("continue"));
    await userEvent.click(screen.getByTestId("continue"));
    expect(screen.getByRole("heading", { name: "New Project" })).toBeTruthy();
    expect(client.sentOf("settingsSet")).toEqual([]);
    if (!screen.queryByTestId("repo")) await userEvent.click(screen.getByTestId("repo-open"));
    await userEvent.click(await screen.findByTestId("repo"));
    await userEvent.click(screen.getByTestId("sheet-primary"));
    await waitFor(() => expect(location.pathname).toBe("/p/p7"));
    expect(client.sentOf("settingsSet")).toHaveLength(1);
    expect(client.sentOf("settingsSet")[0]).toMatchObject({ onboarded: true, timeZone: "Europe/Paris" });
  });

  test("an owner with no passkey and no recovery codes meets Add a Passkey first, step 2 of 5", async () => {
    start({ onboarded: false, projects: [], auth: { passkeys: 0, recoveryCodes: 0 } });
    expect(await screen.findByTestId("add-passkey-step")).toBeTruthy();
    expect(screen.getByTestId("onb-step").textContent).toBe("Step 2 of 5");
  });

  test("Skip on New Project finishes onboarding too", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ providers: { github: false } }) })),
    );
    const { client } = start({ onboarded: false, projects: [], auth: { passkeys: 1 } });
    keepSettings(client);
    client.on("repositoryList", () => ({ case: "repositories", value: { app: false } }));
    client.fleet = fleetView({ machines: [machineVm()] });
    await userEvent.click(await screen.findByTestId("continue"));
    await userEvent.click(await screen.findByTestId("continue"));
    expect(await screen.findByTestId("no-github-app")).toBeTruthy();
    await userEvent.click(screen.getByTestId("skip"));
    await waitFor(() => expect(client.sentOf("settingsSet")[0]).toMatchObject({ onboarded: true }));
    expect((await screen.findByTestId("getting-started")).textContent).toContain("3 of 5");
  });
});

describe("signed in on a wide window", () => {
  test("resizing to a phone's width swaps the window for the phone's pages", async () => {
    start({ wide: true, path: "/inbox" });
    await screen.findByTestId("mac-window");
    act(() => setWindowWidth(390));
    await waitFor(() => expect(screen.queryByTestId("mac-window")).toBeNull());
    expect(screen.getByRole("button", { name: "Inbox" })).toBeTruthy();
  });
});
