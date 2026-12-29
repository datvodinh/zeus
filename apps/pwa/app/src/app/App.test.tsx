import { type AuthState, authState, type Client } from "@app/client";
import { act, cleanup, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { navigate } from "../lib/router.ts";
import { FakeClient } from "../test/fakeClient.ts";
import { settings } from "../test/settingsKit.ts";
import { approvalVm, fleetView, inboxView, loginVm, machineVm, questionVm } from "../test/vm.ts";
import { setWindowWidth } from "../test/window.ts";
import { App } from "./App.tsx";

const { openClient } = vi.hoisted(() => ({ openClient: vi.fn<() => Promise<Client>>() }));

vi.mock("@app/client", async (orig) => {
  const real = await orig<typeof import("@app/client")>();
  return {
    ...real,
    authState: vi.fn(),
    signOut: vi.fn(() => Promise.resolve()),
    passkeySignIn: vi.fn(),
    Client: { open: openClient },
  };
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
  timeZone?: string;
}

const two = [
  { id: "p1", name: "Site" },
  { id: "p2", name: "Billing" },
];

function start(w: World = {}) {
  let kept = settings({ onboarded: w.onboarded ?? true, timeZone: w.timeZone ?? "Europe/Paris" });
  const client = new FakeClient()
    .on("settingsGet", () => ({ case: "settings", value: kept }))
    .on("settingsSet", (next: typeof kept) => {
      kept = next;
      return undefined;
    })
    .on("projectList", (v: { archived?: boolean }) => ({
      case: "projects",
      value: { projects: v.archived ? [] : (w.projects ?? two) },
    }))
    .on("repositoryList", () => ({ case: "repositories", value: { app: true, owners: ["acme"] } }))
    .on("projectCreate", () => ({ case: "project", value: { project: { id: "p7" } } }));
  vi.mocked(authState).mockResolvedValue(authOf({ signedIn: true, ...w.auth }));
  openClient.mockResolvedValue(client.asClient());
  history.replaceState(null, "", w.path ?? "/");
  setWindowWidth(w.wide ? 1200 : 390);
  render(<App />);
  return client;
}

const door = () => document.querySelector<HTMLElement>(".inside")?.dataset.door;
const gate = () => document.querySelector<HTMLElement>(".gate")?.dataset.phase;
const press = (testId: string) => userEvent.click(screen.getByTestId(testId));

const here = (timeZone: string) =>
  vi
    .spyOn(Intl.DateTimeFormat.prototype, "resolvedOptions")
    .mockReturnValue({ timeZone } as Intl.ResolvedDateTimeFormatOptions);

beforeEach(() => {
  here("Europe/Paris");
  sessionStorage.clear();
  localStorage.clear();
  vi.mocked(authState).mockReset();
  openClient.mockReset();
});
afterEach(() => {
  vi.useRealTimers();
});

describe("signed out", () => {
  test.each([
    ["with the setup link, the welcome", { setup: true }, "/#setup=tok-1", "welcome"],
    ["with no owner and no link, how to get the link", { setup: true }, "/", "no-owner"],
    ["on a broker with an owner, sign-in", {}, "/", "signin"],
    ["with a sign-in that still needs the passkey, the passkey", { needPasskey: true }, "/", "passkey"],
    ["with an owner link from the server, adding a new passkey", {}, "/#recover=link-1", "recover"],
  ])("%s", async (_, auth, path, testId) => {
    start({ auth: { signedIn: false, ...auth }, path });
    expect(await screen.findByTestId(testId)).toBeTruthy();
    expect(location.hash).toBe("");
    expect(openClient).not.toHaveBeenCalled();
  });

  test("what a provider refused is said at sign-in", async () => {
    start({ auth: { signedIn: false }, path: "/#auth=error:GitHub said no" });
    expect((await screen.findByTestId("error")).textContent).toBe("GitHub said no");
  });

  test("while the session is unknown, and when reading it fails, nothing of the app is shown", async () => {
    vi.mocked(authState).mockRejectedValue(new Error("Service Unavailable"));
    render(<App />);
    await waitFor(() => expect(authState).toHaveBeenCalled());
    expect(screen.queryByTestId("signin")).toBeNull();
    expect(screen.queryByTestId("main")).toBeNull();
    expect(openClient).not.toHaveBeenCalled();
  });

  test("a server that does not answer yet is asked again, and nothing says later that it failed", async () => {
    vi.useFakeTimers();
    vi.mocked(authState).mockRejectedValueOnce(new Error("Service Unavailable")).mockResolvedValue(authOf());
    render(<App />);
    await act(() => vi.advanceTimersByTimeAsync(1000));
    expect(screen.queryByTestId("signin")).toBeNull();
    await act(() => vi.advanceTimersByTimeAsync(1500));
    expect(screen.getByTestId("signin")).toBeTruthy();
    expect(screen.queryByTestId("error")).toBeNull();
    expect(authState).toHaveBeenCalledTimes(2);
  });
});

describe("signed in on a phone", () => {
  test("opens the client once and lands on Projects with the tab bar", async () => {
    const client = start();
    expect(await screen.findByTestId("projects")).toBeTruthy();
    expect(openClient).toHaveBeenCalledTimes(1);
    expect(screen.getAllByTestId("project-card")).toHaveLength(2);
    expect(screen.getByRole("button", { name: "Projects" }).getAttribute("aria-current")).toBe("page");
    expect(client.sentOf("projectList")).toEqual([{}, { archived: true }]);
  });

  test("the Inbox tab counts a step and its confirmation once, with sign-ins and questions", async () => {
    const client = start();
    await screen.findByTestId("projects");
    expect(screen.queryByTestId("inbox-badge")).toBeNull();
    client.inbox = inboxView({
      pending: [approvalVm({ question: "q2" }), approvalVm({ id: "a2" })],
      logins: [loginVm()],
      questions: [questionVm(), questionVm({ id: "q2", from: "policy" })],
    });
    act(() => client.emit("inbox"));
    expect((await screen.findByTestId("inbox-badge")).textContent).toBe("4");
    expect(screen.getByRole("button", { name: "Inbox, 4 waiting" })).toBeTruthy();
  });

  test("a lost connection is said where the title stands", async () => {
    const client = start();
    await screen.findByTestId("projects");
    act(() => client.setConnection("offline"));
    expect((await screen.findByTestId("offline")).textContent).toBe("Connecting");
    act(() => client.setConnection("open"));
    await waitFor(() => expect(screen.queryByTestId("offline")).toBeNull());
  });

  test("a connection that ends signed out reads the session again and returns to sign-in, closing the client", async () => {
    const client = start();
    await screen.findByTestId("projects");
    vi.mocked(authState).mockResolvedValue(authOf({ signedIn: false }));
    act(() => client.setConnection("signed_out"));
    expect(await screen.findByTestId("signin")).toBeTruthy();
    await waitFor(() => expect(client.closed).toBe(true));
  });

  test("activity on a chat, the inbox or the fleet reloads the projects once, shortly after", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const client = start();
    await screen.findByTestId("projects");
    act(() => {
      client.emit("chat:p1");
      client.emit("inbox");
      client.emit("fleet");
      client.emit("thread:t1");
    });
    await act(() => vi.advanceTimersByTimeAsync(500));
    expect(client.sentOf("projectList")).toHaveLength(2);
    await act(() => vi.advanceTimersByTimeAsync(200));
    expect(client.sentOf("projectList")).toHaveLength(4);
    await act(() => vi.advanceTimersByTimeAsync(30000));
    expect(client.sentOf("projectList")).toHaveLength(6);
  });
});

describe("the window between the sign-in page and the app", () => {
  const byGitHub = { providers: { email: false, github: true, apple: false } };

  test("a page opened while signed in shows the app at once, without the sign-in window", async () => {
    start();
    await screen.findByTestId("projects");
    expect(gate()).toBeUndefined();
    expect(door()).toBe("in");
  });

  test("back from GitHub it waits, draws the check, and opens into the app once that is there", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    start({ path: "/#auth=ok", auth: byGitHub });
    expect(gate()).toBe("waits");
    expect(location.hash).toBe("");
    await waitFor(() => expect(gate()).toBe("checks"));
    await screen.findByTestId("projects");
    await act(() => vi.advanceTimersByTimeAsync(800));
    expect(gate()).toBe("enters");
    await act(() => vi.advanceTimersByTimeAsync(800));
    expect(gate()).toBeUndefined();
    expect(door()).toBe("in");
  });

  test("it stays closed for as long as the app is not there", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    start({ path: "/#auth=ok", auth: byGitHub });
    openClient.mockReturnValue(new Promise(() => {}));
    await waitFor(() => expect(gate()).toBe("checks"));
    await act(() => vi.advanceTimersByTimeAsync(5000));
    expect(gate()).toBe("checks");
  });

  test("a passkey goes in the same way, and Sign Out comes back out to the first page", async () => {
    vi.stubGlobal("PublicKeyCredential", () => {});
    const client = start({ auth: { signedIn: false } });
    await screen.findByTestId("signin");
    vi.mocked(authState).mockResolvedValue(authOf({ signedIn: true }));
    await press("passkey-signin");
    await waitFor(() => expect(door()).toBe("in"), { timeout: 4000 });
    act(() => navigate("/settings/account"));
    vi.mocked(authState).mockResolvedValue(authOf());
    await userEvent.click(await screen.findByTestId("sign-out"));
    await waitFor(() => expect(gate()).toBe("leaves"));
    expect(screen.getByTestId("sign-out")).toBeTruthy();
    await waitFor(() => expect(gate()).toBe("rests"), { timeout: 2000 });
    expect(location.pathname).toBe("/");
    expect(client.closed).toBe(true);
    vi.unstubAllGlobals();
  });

  test("a sign-in that ends on the passkey page goes straight in", async () => {
    start({ auth: { signedIn: false, needPasskey: true } });
    await screen.findByTestId("passkey");
    vi.mocked(authState).mockResolvedValue(authOf({ signedIn: true }));
    await press("passkey-go");
    await screen.findByTestId("projects");
    expect(gate()).toBeUndefined();
  });
});

describe("the account's time zone", () => {
  test("is this browser's when none was ever chosen, and is sent once", async () => {
    here("Asia/Ho_Chi_Minh");
    const client = start({ timeZone: "UTC" });
    await screen.findByTestId("projects");
    await waitFor(() => expect(client.sentOf("settingsSet")).toHaveLength(1));
    expect(client.sentOf("settingsSet")[0]).toMatchObject({ timeZone: "Asia/Ho_Chi_Minh", onboarded: true });
    act(() => client.emit("projects"));
    expect(client.sentOf("settingsSet")).toHaveLength(1);
  });

  test("follows a device that moves, and is left alone by one that stays", async () => {
    here("Asia/Ho_Chi_Minh");
    localStorage.setItem("timeZoneTaken", "Asia/Ho_Chi_Minh");
    const stays = start({ timeZone: "Europe/Paris" });
    await screen.findByTestId("projects");
    expect(stays.sentOf("settingsSet")).toEqual([]);
    cleanup();
    here("Asia/Tokyo");
    const moves = start({ timeZone: "Europe/Paris" });
    await waitFor(() => expect(moves.sentOf("settingsSet")).toMatchObject([{ timeZone: "Asia/Tokyo" }]));
  });
});

describe("the first run", () => {
  test("from the agents found on a machine to the first project, which finishes it", async () => {
    const client = start({ onboarded: false, projects: [] });
    client.fleet = fleetView({ machines: [machineVm()] });
    expect(await screen.findByTestId("connect")).toBeTruthy();
    await press("back");
    expect(screen.getByTestId("pair")).toBeTruthy();
    await press("continue");
    await press("continue");
    await userEvent.type(screen.getByTestId("project-name"), "Invoice Tool");
    expect(client.sentOf("settingsSet")).toEqual([]);
    await waitFor(() => expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(false));
    await press("sheet-primary");
    await waitFor(() => expect(location.pathname).toBe("/p/p7"));
    expect(client.sentOf("settingsSet")).toEqual([
      expect.objectContaining({ onboarded: true, timeZone: "Europe/Paris" }),
    ]);
  });

  test("an owner with no passkey and no recovery codes meets Add a Passkey first", async () => {
    start({ onboarded: false, projects: [], auth: { passkeys: 0, recoveryCodes: 0 } });
    expect(await screen.findByTestId("add-passkey-step")).toBeTruthy();
  });

  test("Not Now at the machine or at the project ends it too, and Getting started keeps the rest", async () => {
    const client = start({ onboarded: false, projects: [], auth: { passkeys: 1 } });
    expect(await screen.findByTestId("pair")).toBeTruthy();
    await press("skip");
    await waitFor(() => expect(client.sentOf("settingsSet")[0]).toMatchObject({ onboarded: true }));
    expect((await screen.findByTestId("gs-computer")).dataset.done).toBe("false");
    expect(screen.getByTestId("gs-passkey").dataset.done).toBe("true");
  });
});

describe("a wide window", () => {
  test("starts in the last project; a phone's width swaps it for the phone's pages", async () => {
    localStorage.setItem("lastProject", "p2");
    start({ wide: true });
    await screen.findByTestId("mac-window");
    expect(location.pathname).toBe("/p/p2");
    act(() => setWindowWidth(390));
    await waitFor(() => expect(screen.queryByTestId("mac-window")).toBeNull());
    expect(within(screen.getByTestId("main")).getByTestId("chat-drop")).toBeTruthy();
  });
});
