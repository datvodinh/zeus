import { signOut } from "@app/client";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import type { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { settingsClient } from "../../test/settingsKit.ts";
import { fleetView, machineVm } from "../../test/vm.ts";
import { SettingsScreen } from "./SettingsScreen.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  signOut: vi.fn(() => Promise.resolve()),
}));

beforeEach(() => {
  vi.mocked(signOut).mockClear();
});

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

function show(props: { tab?: string; id?: string } = {}, opts: { client?: FakeClient; wide?: boolean } = {}) {
  const client = (opts.client ?? settingsClient())
    .on("backupList", () => ({ case: "backups", value: { publicKey: "pk" } }))
    .on("agentList", () => ({ case: "agents", value: { agents: [{ id: "a1" }, { id: "a2" }] } }))
    .on("credentialList", () => ({ case: "credentials", value: { credentials: [{ name: "X" }] } }))
    .on("machineList", () => ({ case: "machines", value: { machines: [] } }));
  client.fleet = fleetView({ machines: [machineVm(), machineVm({ id: "m2", status: "pending" })] });
  renderScreen(
    <>
      <SettingsScreen {...props} />
      <Toasts />
    </>,
    { client, wide: opts.wide },
  );
  return client;
}

describe("the list on a phone", () => {
  test("shows Backup's state and the counts of machines, agents and credentials", async () => {
    show();
    await waitFor(() => expect(screen.getByTestId("backup").textContent).toContain("On"));
    expect(screen.getByTestId("go-machines").textContent).toBe("Machines1");
    await waitFor(() => expect(screen.getByTestId("go-agents").textContent).toBe("Agents2"));
    await waitFor(() => expect(screen.getByTestId("go-credentials").textContent).toBe("Credentials1"));
    expect(screen.getByTestId("title").textContent).toBe("Settings");
  });

  test.each([
    ["profile", "/settings/accounts"],
    ["backup", "/settings/backup"],
    ["go-machines", "/machines"],
    ["go-agents", "/machines/agents"],
    ["go-credentials", "/machines/credentials"],
    ["ask-before", "/settings/approvals"],
    ["go-general", "/settings/general"],
    ["go-usage", "/settings/usage"],
    ["go-advanced", "/settings/advanced"],
  ])("the %s row goes to %s", async (row, path) => {
    show();
    await userEvent.click(await screen.findByTestId(row));
    expect(location.pathname).toBe(path);
  });

  test("the production switch says Face ID and saves hold or hold with the passkey", async () => {
    const client = show();
    const sw = await screen.findByRole("switch", { name: "Face ID for production" });
    expect(sw.getAttribute("aria-checked")).toBe("true");
    await userEvent.click(sw);
    await waitFor(() => expect(sw.getAttribute("aria-checked")).toBe("false"));
    expect(client.sentOf("settingsSet")[0]).toMatchObject({
      approveProdWith: "hold",
      timeZone: "Europe/Paris",
    });
    await userEvent.click(sw);
    await waitFor(() => expect(client.sentOf("settingsSet")[1]?.approveProdWith).toBe("hold_passkey"));
  });

  test("quiet hours offer Off and the three spans, plus one saved from elsewhere", async () => {
    const client = show({}, { client: settingsClient({ quietHours: "20:00-06:00" }) });
    const quiet = await screen.findByLabelText<HTMLSelectElement>("Quiet hours");
    expect([...quiet.options].map((o) => o.text)).toEqual([
      "8 PM – 6 AM",
      "Off",
      "9 PM – 7 AM",
      "10 PM – 7 AM",
      "11 PM – 8 AM",
    ]);
    await userEvent.selectOptions(quiet, "22:00-07:00");
    await waitFor(() => expect(client.sentOf("settingsSet")[0]?.quietHours).toBe("22:00-07:00"));
  });

  test("a refused save is said in a toast and the switch stays as it was", async () => {
    show({}, { client: settingsClient().fail("settingsSet", "denied", "Only the owner changes settings") });
    const sw = await screen.findByRole("switch", { name: "Face ID for production" });
    await userEvent.click(sw);
    await waitFor(() =>
      expect(screen.getByTestId("toast").textContent).toBe("Only the owner changes settings"),
    );
    expect(sw.getAttribute("aria-checked")).toBe("true");
  });

  test("Sign Out ends the session and leaves for the start page", async () => {
    const assign = vi.fn();
    vi.stubGlobal("location", { assign, pathname: "/settings", search: "" });
    show();
    await userEvent.click(screen.getByTestId("sign-out"));
    await waitFor(() => expect(assign).toHaveBeenCalledWith("/"));
    expect(signOut).toHaveBeenCalledTimes(1);
  });

  test("Back goes to Projects", async () => {
    history.replaceState(null, "", "/settings");
    show();
    await userEvent.click(screen.getByRole("button", { name: "Projects" }));
    expect(location.pathname).toBe("/");
  });
});

describe("the list in the wide window", () => {
  test("leaves Machines, Agents and Credentials to the sidebar and says Touch ID", async () => {
    show({}, { wide: true });
    expect(await screen.findByRole("switch", { name: "Touch ID for production" })).toBeTruthy();
    expect(screen.queryByTestId("go-machines")).toBeNull();
    expect(screen.queryByTestId("go-agents")).toBeNull();
    expect(screen.queryByTestId("go-credentials")).toBeNull();
  });

  test("Close returns to the last project, or the start when there is none", async () => {
    show({}, { wide: true });
    localStorage.setItem("lastProject", "p4");
    await userEvent.click(screen.getByTestId("settings-close"));
    expect(location.pathname).toBe("/p/p4");
    localStorage.removeItem("lastProject");
    await userEvent.click(screen.getByTestId("settings-close"));
    expect(location.pathname).toBe("/");
  });

  test("a press on the dimmed page around the window closes it; one inside does not", () => {
    history.replaceState(null, "", "/settings");
    show({}, { wide: true });
    fireEvent.mouseDown(screen.getByTestId("settings"));
    expect(location.pathname).toBe("/settings");
    fireEvent.mouseDown(screen.getByTestId("settings").parentElement as Element);
    expect(location.pathname).toBe("/");
  });

  test("a page has Back to the list in place of Close", async () => {
    history.replaceState(null, "", "/settings/general");
    show({ tab: "general" }, { wide: true });
    expect(screen.getByTestId("title").textContent).toBe("General");
    expect(screen.queryByTestId("settings-close")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(location.pathname).toBe("/settings");
  });
});

describe("pages", () => {
  test.each([
    ["usage", "Usage"],
    ["general", "General"],
    ["accounts", "Accounts"],
    ["approvals", "Agents Ask Before"],
    ["backup", "Backup"],
    ["advanced", "Advanced"],
  ])("the %s tab is the %s page", async (tab, title) => {
    show({ tab });
    expect(screen.getByTestId("title").textContent).toBe(title);
    expect(await screen.findByTestId(`settings-${tab}`)).toBeTruthy();
    expect(screen.queryByTestId("settings-phone")).toBeNull();
  });

  test("a tab that does not exist is the list", () => {
    show({ tab: "nope" });
    expect(screen.getByTestId("title").textContent).toBe("Settings");
    expect(screen.getByTestId("settings-phone")).toBeTruthy();
  });

  test("a page's Back goes to the list", async () => {
    show({ tab: "advanced" });
    await userEvent.click(screen.getByRole("button", { name: "Settings" }));
    expect(location.pathname).toBe("/settings");
  });

  test("General saves the time zone and the model for new threads, keeping every other setting", async () => {
    const client = show({ tab: "general" });
    const page = await screen.findByTestId("settings-general");
    await userEvent.selectOptions(within(page).getByLabelText("Time zone"), "Asia/Tokyo");
    await waitFor(() =>
      expect(client.sentOf("settingsSet")[0]).toMatchObject({ timeZone: "Asia/Tokyo", dailySpendCapUsd: 10 }),
    );
    const model = await within(page).findByLabelText<HTMLSelectElement>("Model for new threads");
    expect([...model.options].map((o) => o.text)).toEqual(["Default", "Opus", "Sonnet"]);
    await userEvent.selectOptions(model, "sonnet");
    await waitFor(() =>
      expect(client.sentOf("settingsSet")[1]).toMatchObject({
        timeZone: "Asia/Tokyo",
        defaultWorkerModel: "sonnet",
      }),
    );
    expect(client.sentOf("modelsList")[0]).toEqual({ harness: "claude-code", refresh: false });
  });

  test("Advanced saves the limits as numbers and names a zero cap in words", async () => {
    const client = show({ tab: "advanced" });
    const page = await screen.findByTestId("settings-advanced");
    const spend = within(page).getByLabelText<HTMLSelectElement>("API key spend a day");
    expect(spend.value).toBe("10");
    expect(spend.options[0]?.text).toBe("No API key use");
    await userEvent.selectOptions(spend, "0");
    await userEvent.selectOptions(within(page).getByLabelText("Threads at once"), "5");
    await waitFor(() => expect(client.sentOf("settingsSet")).toHaveLength(2));
    expect(client.sentOf("settingsSet")[0]?.dailySpendCapUsd).toBe(0);
    expect(client.sentOf("settingsSet")[1]).toMatchObject({
      maxParallelPerSubscription: 5,
      dailySpendCapUsd: 0,
    });
  });
});
