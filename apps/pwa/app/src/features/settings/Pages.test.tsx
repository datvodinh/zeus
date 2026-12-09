import { type AuthState, addPasskey, phrase, RequestError, signOut } from "@app/client";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { AuthContext } from "../../hooks/useAuth.ts";
import { useToast } from "../../lib/toast.ts";
import { at } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { settings } from "../../test/settingsKit.ts";
import { fleetView, machineVm, usageVm } from "../../test/vm.ts";
import { Accounts } from "./Accounts.tsx";
import { Approvals } from "./Approvals.tsx";
import { Backup } from "./Backup.tsx";
import { Usage } from "./Usage.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  signOut: vi.fn(() => Promise.resolve()),
  addPasskey: vi.fn(),
  phrase: { make: vi.fn(), publicKey: vi.fn() },
}));

const words = "legal winner thank year wave sausage worth useful legal winner thank yellow";

beforeEach(() => {
  vi.mocked(addPasskey).mockReset().mockResolvedValue({});
  vi.mocked(signOut).mockClear();
  vi.mocked(phrase.make).mockReset().mockReturnValue(words);
  vi.mocked(phrase.publicKey).mockReset().mockReturnValue("PUBLIC");
});
afterEach(() => {
  vi.useRealTimers();
});

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}
const toastText = () => screen.getByTestId("toast").textContent;

const cell = (label: string) => screen.getByText(label).closest(".mcell") as HTMLElement;

const authOf = (over: Partial<AuthState> = {}): AuthState => ({
  setup: true,
  signedIn: true,
  name: "Sam",
  providers: { email: true, github: false, apple: false },
  ...over,
});

const session = (auth: AuthState, refresh: () => Promise<void>) => ({ auth, refresh });

function showAccounts(auth: AuthState) {
  const refresh = vi.fn(() => Promise.resolve());
  const value = session(auth, refresh);
  renderScreen(
    <AuthContext.Provider value={value}>
      <Accounts />
      <Toasts />
    </AuthContext.Provider>,
  );
  return refresh;
}

describe("Accounts", () => {
  test("shows the email, and a dash for GitHub where the server has no GitHub sign-in", () => {
    showAccounts(authOf({ email: "sam@example.com" }));
    expect(cell("Email").textContent).toBe("Emailsam@example.com");
    expect(cell("GitHub").textContent).toBe("GitHub—");
    expect(screen.queryByText("Apple")).toBeNull();
  });

  test("offers to connect the providers the server has and the owner has not", () => {
    showAccounts(authOf({ providers: { email: true, github: true, apple: true } }));
    expect(cell("Email").textContent).toBe("Email—");
    expect(within(cell("GitHub")).getByRole("link").getAttribute("href")).toBe("/v1/auth/github/start");
    expect(within(cell("Apple")).getByRole("link").getAttribute("href")).toBe("/v1/auth/apple/start");
  });

  test("connected providers are named, with nothing to connect", () => {
    showAccounts(
      authOf({ github: "samhub", apple: true, providers: { email: true, github: true, apple: true } }),
    );
    expect(cell("GitHub").textContent).toBe("GitHubsamhub");
    expect(cell("Apple").textContent).toBe("AppleConnected");
    expect(screen.queryByRole("link")).toBeNull();
  });

  test.each([
    [undefined, "No passkey"],
    [0, "No passkey"],
    [1, "1 passkey"],
    [3, "3 passkeys"],
  ])("%s passkeys read %s", (passkeys, want) => {
    showAccounts(authOf({ passkeys }));
    expect(screen.getByText(want)).toBeTruthy();
  });

  test("adding a passkey names it after this device, shows the recovery codes once and refreshes the session", async () => {
    vi.stubGlobal("navigator", { platform: "MacIntel" });
    vi.mocked(addPasskey).mockResolvedValue({ recoveryCodes: ["aaaa-bbbb", "cccc-dddd"] });
    const refresh = showAccounts(authOf());
    expect(screen.queryByTestId("recovery-codes")).toBeNull();
    await userEvent.click(screen.getByTestId("add-passkey"));
    await waitFor(() => expect(refresh).toHaveBeenCalledTimes(1));
    expect(addPasskey).toHaveBeenCalledWith(undefined, "MacIntel");
    expect([...screen.getByTestId("recovery-codes").children].map((c) => c.textContent)).toEqual([
      "aaaa-bbbb",
      "cccc-dddd",
    ]);
    expect(toastText()).toBe("Passkey added");
  });

  test("a second passkey comes with no recovery codes", async () => {
    const refresh = showAccounts(authOf({ passkeys: 1 }));
    await userEvent.click(screen.getByTestId("add-passkey"));
    await waitFor(() => expect(refresh).toHaveBeenCalled());
    expect(screen.queryByTestId("recovery-codes")).toBeNull();
  });

  test("a passkey that was not made says why and refreshes nothing", async () => {
    vi.mocked(addPasskey).mockRejectedValue(new Error("No passkey was made"));
    const refresh = showAccounts(authOf());
    await userEvent.click(screen.getByTestId("add-passkey"));
    await waitFor(() => expect(toastText()).toBe("No passkey was made"));
    expect(refresh).not.toHaveBeenCalled();
  });

  test("Sign Out ends the session and leaves for the start page", async () => {
    const where = { href: "/settings/accounts" };
    vi.stubGlobal("location", where);
    showAccounts(authOf());
    await userEvent.click(screen.getByTestId("sign-out"));
    await waitFor(() => expect(where.href).toBe("/"));
    expect(signOut).toHaveBeenCalledTimes(1);
  });
});

describe("Approvals", () => {
  type Rule = { id: string; pattern: string; harness?: string; env?: string; expiresMs?: bigint };

  function show(over: Parameters<typeof settings>[0] = {}, rules: Rule[] = []) {
    let list = rules;
    const client = new FakeClient()
      .on("ruleList", () => ({ case: "rules", value: { rules: list } }))
      .on("ruleDelete", ({ id }: { id: string }) => {
        list = list.filter((r) => r.id !== id);
        return undefined;
      });
    const save = vi.fn(() => Promise.resolve());
    renderScreen(<Approvals s={settings(over)} save={save} />, { client });
    return { client, save };
  }

  test("how you approve: each control saves its own setting", async () => {
    const { save } = show();
    await userEvent.selectOptions(screen.getByTestId("approve-prod-with"), "hold");
    await userEvent.click(screen.getByRole("switch", { name: "Approvals on iPhone" }));
    await userEvent.selectOptions(screen.getByLabelText("Quiet hours"), "21:00-07:00");
    expect(save.mock.calls).toEqual([
      [{ approveProdWith: "hold" }],
      [{ approvalsOnPhone: false }],
      [{ quietHours: "21:00-07:00" }],
    ]);
  });

  test("an environment without a default works on its own; changing one keeps the others", async () => {
    const { save } = show({ envDefaults: { dev: "auto", prod: "ask_every" } });
    expect(screen.getByLabelText<HTMLSelectElement>("staging").value).toBe("auto");
    expect(screen.getByLabelText<HTMLSelectElement>("prod").value).toBe("ask_every");
    await userEvent.selectOptions(screen.getByLabelText("staging"), "ask_installs");
    expect(save).toHaveBeenCalledWith({
      envDefaults: { dev: "auto", prod: "ask_every", staging: "ask_installs" },
    });
  });

  test("messages from threads are accepted unless set; changing one keeps the others", async () => {
    const { save } = show({ envInbound: { prod: "refuse" } });
    expect(screen.getByTestId<HTMLSelectElement>("inbound-dev").value).toBe("accept");
    expect(screen.getByTestId<HTMLSelectElement>("inbound-prod").value).toBe("refuse");
    await userEvent.selectOptions(screen.getByTestId("inbound-dev"), "ask");
    expect(save).toHaveBeenCalledWith({ envInbound: { prod: "refuse", dev: "ask" } });
  });

  test("with no standing rule the group is not shown", async () => {
    const { client } = show();
    await waitFor(() => expect(client.sentOf("ruleList")).toHaveLength(1));
    expect(screen.queryByTestId("rules")).toBeNull();
  });

  test("a rule reads its pattern, agent and environment, and how long it has left", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(at(2026, 3, 10, 12));
    show({}, [
      {
        id: "r1",
        pattern: "npm test",
        harness: "codex",
        env: "prod",
        expiresMs: BigInt(at(2026, 3, 12, 13)),
      },
      { id: "r2", pattern: "git status" },
      { id: "r3", pattern: "ls", harness: "mine", env: "lab", expiresMs: BigInt(at(2026, 3, 1)) },
    ]);
    const rows = await screen.findAllByTestId("rule");
    expect(rows.map((r) => r.textContent)).toEqual([
      "npm test · Codex · Prod3 days left",
      "git statusNo end",
      "ls · mine · lab0 days left",
    ]);
  });

  test("a rule opens to Delete Rule, which deletes it and reads the list again", async () => {
    const { client } = show({}, [
      { id: "r1", pattern: "npm test" },
      { id: "r2", pattern: "git status" },
    ]);
    const [first] = await screen.findAllByTestId("rule");
    expect(screen.queryByTestId("delete-rule")).toBeNull();
    await userEvent.click(first as HTMLElement);
    await userEvent.click(first as HTMLElement);
    expect(screen.queryByTestId("delete-rule")).toBeNull();
    await userEvent.click(first as HTMLElement);
    await userEvent.click(screen.getByTestId("delete-rule"));
    await waitFor(() => expect(screen.getAllByTestId("rule")).toHaveLength(1));
    expect(client.sentOf("ruleDelete")).toEqual([{ id: "r1" }]);
    expect(screen.getByTestId("rule").textContent).toContain("git status");
  });
});

describe("Backup", () => {
  type B = { project: string; atMs?: bigint; waitsFor?: string };

  function show(start: { publicKey?: string; backups?: B[] } = {}, refuse = "") {
    let key = start.publicKey ?? "";
    const client = new FakeClient()
      .on("backupList", () => ({ case: "backups", value: { publicKey: key, backups: start.backups ?? [] } }))
      .on("backupKeySet", ({ publicKey }: { publicKey: string }) => {
        if (refuse) throw new RequestError("denied", refuse);
        key = publicKey;
        return undefined;
      });
    client.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio" })] });
    renderScreen(
      <>
        <Backup />
        <Toasts />
      </>,
      { client, projects: [project({ id: "p1", name: "Site" })] },
    );
    return client;
  }

  test("off: turning it on sends only the public half, then shows the twelve words once", async () => {
    const client = show();
    await userEvent.click(await screen.findByTestId("backup-on"));
    const sheet = await screen.findByTestId("phrase-words");
    expect(client.sentOf("backupKeySet")).toEqual([{ publicKey: "PUBLIC" }]);
    expect(JSON.stringify(client.sent)).not.toContain("legal");
    expect([...sheet.querySelectorAll("b")].map((b) => b.textContent).join(" ")).toBe(words);
    expect([...sheet.querySelectorAll(".l3")].map((n) => n.textContent)).toEqual(
      Array.from({ length: 12 }, (_, i) => String(i + 1)),
    );
    await userEvent.click(screen.getByTestId("phrase-saved"));
    expect(screen.queryByTestId("phrase-sheet")).toBeNull();
    expect(await screen.findByTestId("backup-list")).toBeTruthy();
  });

  test("a broker that refuses the key shows no words and stays off", async () => {
    show({}, "Backups need object storage");
    await userEvent.click(await screen.findByTestId("backup-on"));
    await waitFor(() => expect(toastText()).toBe("Backups need object storage"));
    expect(screen.queryByTestId("phrase-sheet")).toBeNull();
    expect(screen.getByTestId("backup-off")).toBeTruthy();
  });

  test("on: each project with when it was backed up, or what it waits for", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(at(2026, 3, 10, 12));
    show({
      publicKey: "pk",
      backups: [
        { project: "p1", atMs: BigInt(at(2026, 3, 9, 15)) },
        { project: "p2", waitsFor: "m1" },
        { project: "p3", waitsFor: "gone" },
      ],
    });
    const rows = await screen.findAllByTestId("backup-row");
    expect(rows[0]?.textContent).toMatch(/^SiteYesterday /);
    expect(rows[1]?.textContent).toBe("p2Waiting for Studio");
    expect(rows[2]?.textContent).toBe("p3Waiting");
  });

  test("a new phrase is asked twice before the old one is replaced", async () => {
    const client = show({ publicKey: "pk" });
    const button = await screen.findByTestId("backup-new-phrase");
    await userEvent.click(button);
    expect(button.textContent).toBe("Replace the Phrase");
    expect(client.sentOf("backupKeySet")).toEqual([]);
    await userEvent.click(button);
    await screen.findByTestId("phrase-sheet");
    expect(client.sentOf("backupKeySet")).toEqual([{ publicKey: "PUBLIC" }]);
    expect(button.textContent).toBe("New Recovery Phrase");
  });

  test("turning backup off is asked twice, sends an empty key and returns to the off page", async () => {
    const client = show({ publicKey: "pk" });
    const off = await screen.findByTestId("backup-turn-off");
    await userEvent.click(off);
    expect(client.sentOf("backupKeySet")).toEqual([]);
    await userEvent.click(off);
    expect(await screen.findByTestId("backup-off")).toBeTruthy();
    expect(client.sentOf("backupKeySet")).toEqual([{ publicKey: "" }]);
  });

  test("a refused turn-off is said in a toast and backup stays on", async () => {
    show({ publicKey: "pk" }, "Confirm with your passkey");
    const off = await screen.findByTestId("backup-turn-off");
    await userEvent.click(off);
    await userEvent.click(off);
    await waitFor(() => expect(toastText()).toBe("Confirm with your passkey"));
    expect(screen.getByTestId("backup-list")).toBeTruthy();
  });
});

const meters = () =>
  screen.getAllByTestId("meter").map((m) => {
    const [label, , value] = [...(m.firstElementChild?.children ?? [])].map((c) => c.textContent);
    return [label, value, m.querySelector<HTMLElement>(".pbar i")?.style.width];
  });

describe("Usage", () => {
  type M = { name: string; signIns: { harness: string; state: string }[] };

  function show(usage: ReturnType<typeof usageVm>[], machines: M[] = []) {
    const client = new FakeClient().on("machineList", () => ({ case: "machines", value: { machines } }));
    client.fleet = fleetView({ usage });
    renderScreen(<Usage s={settings()} save={vi.fn(() => Promise.resolve())} />, { client });
  }
  test("nothing reported yet says so, for meters and for sign-ins", async () => {
    show([]);
    expect(screen.getByTestId("usage-empty").textContent).toBe("No usage reported yet");
    expect((await screen.findByTestId("usage-signins-empty")).textContent).toBe(
      "No worker says it is signed in",
    );
  });

  test("a subscription shows its share used, its window and when it resets; meters are ordered by sign-in", () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(at(2026, 3, 10, 12));
    show([
      usageVm({
        login: "codex:subscription",
        provider: "openai",
        window: "7d",
        utilization: 0.256,
        running: 2,
      }),
      usageVm({ login: "claude-code:subscription", provider: "anthropic", window: "5h", utilization: 1.4 }),
      usageVm({ login: "x:subscription", provider: "", window: "" }),
    ]);
    expect(meters()).toEqual([
      ["Claude · subscription · 5-hour limit", "140%", "100%"],
      ["OpenAI · subscription · weekly limit", "26% · 2 running", "25.6%"],
      ["x:subscription · subscription", "0%", "0%"],
    ]);
  });

  test("a reset time is shown as a clock for the 5-hour window and as a day for the weekly one", () => {
    show([
      usageVm({ login: "a:subscription", window: "5h", resetsMs: at(2026, 3, 10, 15, 30) }),
      usageVm({ login: "b:subscription", window: "week", resetsMs: at(2026, 3, 14, 9) }),
    ]);
    const [five, week] = meters();
    expect(five?.[1]).toMatch(/^0% · resets \d{1,2}:30/);
    expect(week?.[1]).toMatch(/^0% · resets .+/);
    expect(week?.[1]).not.toBe(five?.[1]);
  });

  test("an API key shows dollars spent of the cap, and no bar without a cap", () => {
    show([
      usageVm({
        login: "openrouter:api_key",
        provider: "openrouter",
        window: "",
        spendTodayUsd: 2.5,
        spendCapUsd: 10,
        running: 1,
      }),
      usageVm({
        login: "xai:api_key",
        provider: "xai",
        window: "",
        spendTodayUsd: 3,
        spendCapUsd: 0,
        utilization: 0,
      }),
    ]);
    expect(meters()).toEqual([
      ["OpenRouter · API key", "2.50 of 10 dollars today · 1 running", "25%"],
      ["Grok · API key", "3.00 of 0 dollars today", "0%"],
    ]);
  });

  test("each agent lists the workers that say it is signed in, both in order", async () => {
    show(
      [],
      [
        {
          name: "linux-03",
          signIns: [
            { harness: "codex", state: "yes" },
            { harness: "claude-code", state: "yes" },
          ],
        },
        {
          name: "linux-02",
          signIns: [
            { harness: "codex", state: "yes" },
            { harness: "opencode", state: "unknown" },
          ],
        },
        { name: "mac", signIns: [{ harness: "codex", state: "no" }] },
      ],
    );
    expect((await screen.findByTestId("usage-signin-codex")).textContent).toBe("Codexlinux-02, linux-03");
    expect(screen.getByTestId("usage-signin-claude-code").textContent).toBe("Claude Codelinux-03");
    expect(screen.queryByTestId("usage-signin-opencode")).toBeNull();
    expect(
      [...screen.getByTestId("usage-signins").querySelectorAll(".mcell")].map((c) =>
        c.getAttribute("data-testid"),
      ),
    ).toEqual(["usage-signin-claude-code", "usage-signin-codex"]);
  });

  test("the limits are on the page too", () => {
    show([]);
    expect(screen.getByLabelText("Threads at once")).toBeTruthy();
    expect(screen.getByLabelText("API key spend a day")).toBeTruthy();
  });
});
