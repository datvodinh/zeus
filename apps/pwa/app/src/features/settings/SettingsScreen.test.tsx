import { act, cleanup, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { at } from "../../test/controlKit.ts";
import type { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { settings, settingsClient } from "../../test/settingsKit.ts";
import { SettingsScreen } from "./SettingsScreen.tsx";

beforeEach(() => {
  localStorage.clear();
  history.replaceState(null, "", "/settings");
});
afterEach(() => localStorage.clear());

function Said() {
  return <output data-testid="said">{useToast()?.text}</output>;
}

function show(tab?: string, opts: { client?: FakeClient; wide?: boolean } = {}) {
  const client = (opts.client ?? settingsClient())
    .on("backupList", () => ({
      case: "backups",
      value: { publicKey: "pk", backups: [{ project: "p1", atMs: BigInt(at(2026, 3, 2, 15)) }] },
    }))
    .on("ruleList", () => ({ case: "rules", value: { rules: [] } }))
    .on("credentialList", () => ({ case: "credentials", value: { credentials: [] } }));
  renderScreen(
    <>
      <SettingsScreen tab={tab} />
      <Said />
    </>,
    { client, wide: opts.wide },
  );
  return client;
}

describe("on a phone", () => {
  test("each row says how its page is set", async () => {
    show(undefined, {
      client: settingsClient({
        quietHours: "22:00-07:00",
        agentMode: "ask_every",
        network: settings({ network: { onlyListedHosts: true } }).network,
      }),
    });
    await screen.findByText("Ask every step");
    await screen.findByText("Mar 2");
    const page = within(screen.getByTestId("settings-phone"));
    const rows = page.getAllByTestId(/^go-/).map((r) => r.textContent);
    expect(rows).toEqual([
      "Accounts",
      "NotificationsQuiet 22:00 to 7:00",
      "ApprovalsAsk every step",
      "NetworkListed hosts",
      "BackupMar 2",
      "Advanced",
    ]);
  });

  test.each(["accounts", "notifications", "approvals", "network", "backup", "advanced"])(
    "the %s row opens its page",
    async (tab) => {
      show();
      await userEvent.click(await screen.findByTestId(`go-${tab}`));
      expect(location.pathname).toBe(`/settings/${tab}`);
    },
  );

  test.each([
    ["accounts", "settings-accounts", "Accounts"],
    ["general", "settings-advanced", "Advanced"],
    ["usage", "settings-advanced", "Advanced"],
  ])("the address %s is the page %s", async (tab, page, title) => {
    show(tab);
    expect(await screen.findByTestId(page)).toBeTruthy();
    expect(screen.getByTestId("title").textContent).toBe(title);
  });

  test.each(["appearance", "nope"])("the address %s is the first page", (tab) => {
    show(tab);
    expect(screen.getByTestId("settings-phone")).toBeTruthy();
  });
});

describe("the window", () => {
  test("has every page as a tab, and a tab takes the address without a step back", async () => {
    show("accounts", { wide: true });
    const steps = history.length;
    expect(screen.getAllByRole("tab").map((t) => t.textContent)).toEqual([
      "You",
      "Appearance",
      "Notifications",
      "Approvals",
      "Network",
      "Backup",
      "Advanced",
    ]);
    await userEvent.click(screen.getByRole("tab", { name: "Notifications" }));
    expect(location.pathname).toBe("/settings/notifications");
    expect(history.length).toBe(steps);
  });

  test("opens where you left it when the address names no page", () => {
    show("network", { wide: true });
    cleanup();
    show(undefined, { wide: true });
    expect(screen.getByRole("tab", { name: "Network" }).getAttribute("aria-selected")).toBe("true");
  });

  test("Close goes to the last project, or to the start when there is none", async () => {
    show(undefined, { wide: true });
    localStorage.setItem("lastProject", "p4");
    await userEvent.click(screen.getByTestId("settings-close"));
    expect(location.pathname).toBe("/p/p4");
    localStorage.removeItem("lastProject");
    await userEvent.click(screen.getByTestId("settings-close"));
    expect(location.pathname).toBe("/");
  });

  test("Escape closes it, but first what is open over it", async () => {
    show(undefined, { wide: true });
    localStorage.setItem("lastProject", "p4");
    const menu = document.body.appendChild(
      Object.assign(document.createElement("div"), { className: "menu" }),
    );
    await userEvent.keyboard("{Escape}");
    expect(location.pathname).toBe("/settings");
    act(() => menu.remove());
    await userEvent.keyboard("{Escape}");
    expect(location.pathname).toBe("/p/p4");
  });
});

describe("what a page saves", () => {
  test("Notifications offers the usual hours and the one set from elsewhere", async () => {
    const client = show("notifications", { client: settingsClient({ quietHours: "20:00-06:00" }) });
    const quiet = await screen.findByLabelText<HTMLSelectElement>("Quiet hours");
    expect([...quiet.options].map((o) => o.text)).toEqual([
      "Off",
      "21:00 to 7:00",
      "22:00 to 7:00",
      "23:00 to 8:00",
      "20:00 to 6:00",
    ]);
    await userEvent.selectOptions(quiet, "22:00-07:00");
    await waitFor(() => expect(client.sentOf("settingsSet")[0]?.quietHours).toBe("22:00-07:00"));
  });

  test("a refused change is said and taken back", async () => {
    show("notifications", {
      client: settingsClient().fail("settingsSet", "denied", "Only the owner changes settings"),
    });
    const quiet = await screen.findByLabelText<HTMLSelectElement>("Quiet hours");
    await userEvent.selectOptions(quiet, "22:00-07:00");
    await waitFor(() =>
      expect(screen.getByTestId("said").textContent).toBe("Only the owner changes settings"),
    );
    expect(quiet.value).toBe("");
  });

  test("Advanced sends one change at a time and keeps the rest", async () => {
    const client = show("advanced");
    const page = within(await screen.findByTestId("settings-advanced"));
    await userEvent.selectOptions(await page.findByLabelText("Daily API key limit"), "None");
    await userEvent.selectOptions(page.getByLabelText("Threads at once"), "5");
    await userEvent.selectOptions(page.getByLabelText("Time zone"), "Asia/Tokyo");
    const model = await page.findByLabelText<HTMLSelectElement>("New threads use");
    expect([...model.options].map((o) => o.text)).toEqual(["Default", "Opus", "Sonnet"]);
    await userEvent.selectOptions(model, "sonnet");
    await waitFor(() => expect(client.sentOf("settingsSet")).toHaveLength(4));
    expect(client.sentOf("settingsSet")[0]).toMatchObject({
      dailySpendCapUsd: 0,
      maxParallelPerSubscription: 2,
      timeZone: "Europe/Paris",
    });
    expect(client.sentOf("settingsSet")[3]).toMatchObject({
      dailySpendCapUsd: 0,
      maxParallelPerSubscription: 5,
      timeZone: "Asia/Tokyo",
      defaultWorkerModel: "sonnet",
    });
  });
});

describe("Network", () => {
  test("a host that is refused stays in the field with the reason, and is not sent again on leaving", async () => {
    const client = show("network", {
      client: settingsClient().fail("settingsSet", "invalid", "Use a host name like ads.example.com"),
    });
    const field = await screen.findByTestId<HTMLInputElement>("add-host");
    await userEvent.type(field, " not a host {Enter}");
    expect((await screen.findByTestId("add-host-error")).textContent).toBe(
      "Use a host name like ads.example.com",
    );
    expect(field.value).toBe(" not a host ");
    await userEvent.tab();
    expect(client.sentOf("settingsSet")).toHaveLength(1);
    expect(client.sentOf("settingsSet")[0]?.network?.blocked).toEqual(["not a host"]);
  });

  test("a host already in the list is not added twice", async () => {
    const client = show("network", {
      client: settingsClient({ network: { blocked: ["ads.example.com"] } }),
    });
    const field = await screen.findByTestId<HTMLInputElement>("add-host");
    await userEvent.type(field, "ads.example.com{Enter}");
    await waitFor(() => expect(field.value).toBe(""));
    expect(client.sentOf("settingsSet")).toEqual([]);
    expect(screen.getAllByTestId("blocked-host")).toHaveLength(1);
  });
});
