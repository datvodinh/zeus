import { signOut } from "@app/client";
import { cleanup, screen, waitFor, within } from "@testing-library/react";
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
  test.each([
    ["profile", "/settings/accounts"],
    ["backup", "/settings/backup"],
    ["ask-before", "/settings/approvals"],
    ["go-network", "/settings/network"],
    ["go-general", "/settings/general"],
    ["go-usage", "/settings/usage"],
    ["go-advanced", "/settings/advanced"],
  ])("the %s row goes to %s", async (row, path) => {
    show();
    await userEvent.click(await screen.findByTestId(row));
    expect(location.pathname).toBe(path);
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

  test("a refused save is said in a toast and the setting stays as it was", async () => {
    show({}, { client: settingsClient().fail("settingsSet", "denied", "Only the owner changes settings") });
    const quiet = await screen.findByLabelText<HTMLSelectElement>("Quiet hours");
    const was = quiet.value;
    await userEvent.selectOptions(quiet, "22:00-07:00");
    await waitFor(() =>
      expect(screen.getByTestId("toast").textContent).toBe("Only the owner changes settings"),
    );
    expect(quiet.value).toBe(was);
  });
});

describe("the window on the desk", () => {
  beforeEach(() => localStorage.removeItem("settingsTab"));

  test("Close returns to the last project, or the start when there is none", async () => {
    show({}, { wide: true });
    localStorage.setItem("lastProject", "p4");
    await userEvent.click(screen.getByTestId("settings-close"));
    expect(location.pathname).toBe("/p/p4");
    localStorage.removeItem("lastProject");
    await userEvent.click(screen.getByTestId("settings-close"));
    expect(location.pathname).toBe("/");
  });

  test("Escape closes the window, but not while a sheet is open over it", async () => {
    show({}, { wide: true });
    localStorage.setItem("lastProject", "p4");
    const sheet = document.body.appendChild(
      Object.assign(document.createElement("div"), { className: "msheet" }),
    );
    await userEvent.keyboard("{Escape}");
    expect(location.pathname).not.toBe("/p/p4");
    sheet.remove();
    await userEvent.keyboard("{Escape}");
    expect(location.pathname).toBe("/p/p4");
    localStorage.removeItem("lastProject");
  });

  test("every group is a tab, and no row pushes a page", async () => {
    show({}, { wide: true });
    const tabs = screen.getAllByRole("tab");
    expect(tabs.map((t) => t.textContent)).toEqual([
      "General",
      "Appearance",
      "Approvals",
      "Notifications",
      "Network",
      "Account",
      "Usage",
    ]);
    expect(tabs[0]?.getAttribute("aria-selected")).toBe("true");
    expect(await screen.findByTestId("settings-general")).toBeTruthy();
    expect(screen.queryByTestId("settings-phone")).toBeNull();
    expect(screen.queryByRole("button", { name: "Back" })).toBeNull();
    await userEvent.click(screen.getByRole("tab", { name: "Notifications" }));
    expect(location.pathname).toBe("/settings/notifications");
  });

  test.each([
    ["appearance", "Appearance", ["settings-appearance"]],
    ["notifications", "Notifications", ["settings-notifications"]],
    ["accounts", "Account", ["settings-accounts", "settings-backup"]],
    ["backup", "Account", ["settings-accounts", "settings-backup"]],
    ["usage", "Usage", ["settings-usage"]],
    ["advanced", "Usage", ["settings-usage"]],
  ])("the %s address opens the %s tab", async (tab, name, parts) => {
    show({ tab }, { wide: true });
    expect(screen.getByRole("tab", { name }).getAttribute("aria-selected")).toBe("true");
    expect(await Promise.all(parts.map((p) => screen.findByTestId(p)))).toHaveLength(parts.length);
  });

  test("with no tab in the address, the one you had open last is opened again", () => {
    show({ tab: "network" }, { wide: true });
    expect(localStorage.getItem("settingsTab")).toBe("network");
    cleanup();
    show({}, { wide: true });
    expect(screen.getByRole("tab", { name: "Network" }).getAttribute("aria-selected")).toBe("true");
  });

  test("Escape closes the window", async () => {
    localStorage.setItem("lastProject", "p4");
    show({}, { wide: true });
    await userEvent.keyboard("{Escape}");
    expect(location.pathname).toBe("/p/p4");
  });
});

describe("pages", () => {
  test.each([
    ["usage", "Usage"],
    ["general", "General"],
    ["accounts", "Accounts"],
    ["approvals", "Agents Ask Before"],
    ["network", "Network"],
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
