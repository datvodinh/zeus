import { cleanup, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { clearLater } from "../../lib/later.ts";
import { toast } from "../../lib/toast.ts";
import { credential } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { ConnectionScreen } from "./ConnectionScreen.tsx";
import { ConnectionsColumn } from "./ConnectionsColumn.tsx";
import { ConnectionsDesk } from "./ConnectionsDesk.tsx";
import { ConnectionsScreen } from "./ConnectionsScreen.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

afterEach(() => {
  clearLater();
  vi.mocked(toast).mockClear();
});

const stripe = credential({
  name: "stripe",
  keys: [{ key: "STRIPE_KEY", hint: "4242" }],
  description: "\nPayments in test mode\nnever live charges",
  hosts: ["api.stripe.com"],
  allowed: [
    { thread: "t1", title: "Charge the card" },
    { thread: "t2", title: "Refund it" },
    { schedule: "s1", project: "p1", title: "Nightly report" },
  ],
});

function client(
  list = [
    credential({ kind: "github_token", name: "github" }),
    stripe,
    credential({ name: "db", keys: [{ key: "A" }, { key: "B" }] }),
  ],
): FakeClient {
  return new FakeClient()
    .on("credentialList", () => ({ case: "credentials", value: { credentials: list } }))
    .on("agentList", () => ({ case: "agents", value: { agents: [] } }));
}

const rows = () => screen.getAllByTestId("connection-row").map((r) => r.textContent);

test("with no connections the page says so once the list loaded, and offers one", async () => {
  const none = client([credential({ kind: "github_token", name: "github" })]);
  renderScreen(<ConnectionsScreen />, { client: none });
  expect(screen.queryByTestId("connections-empty")).toBeNull();
  expect((await screen.findByTestId("connections-empty")).textContent).toContain("No keys yet");
  await userEvent.click(screen.getByRole("button", { name: "Add a Key" }));
  expect(screen.getByTestId("add-credential-sheet")).toBeTruthy();
});

test("the list says where each one may be used, on the desk where it goes, and a row opens it", async () => {
  renderScreen(<ConnectionsScreen />, { client: client() });
  await screen.findByTestId("connection-list");
  expect(rows()).toEqual(["dbNone yet", "stripe2 threads, 1 schedule"]);
  cleanup();
  renderScreen(<ConnectionsColumn name="stripe" />, { client: client(), wide: true });
  await screen.findByTestId("connection-list");
  expect(rows()).toEqual(["db", "stripeapi.stripe.com"]);
  const [, open] = screen.getAllByTestId("connection-row");
  expect(open?.getAttribute("aria-current")).toBe("true");
  await userEvent.click(open as HTMLElement);
  expect(location.pathname).toBe("/machines/connections/stripe");
});

test("on the desk the first one is open until you pick, and with none the page offers one", async () => {
  renderScreen(<ConnectionsDesk />, { client: client(), wide: true });
  expect((await screen.findByTestId("title")).textContent).toBe("db");
  cleanup();
  renderScreen(<ConnectionsDesk />, { client: client([]), wide: true });
  expect(await screen.findByTestId("empty-add-connection")).toBeTruthy();
  expect(screen.getByTestId("title").textContent).toBe("Keys");
  await userEvent.click(screen.getByTestId("add-connection"));
  expect(screen.getByTestId("add-credential-sheet")).toBeTruthy();
});

test("a long list has a search, over names and what they are for", async () => {
  const more = Array.from({ length: 12 }, (_, i) => credential({ name: `extra-${i}` }));
  renderScreen(<ConnectionsScreen />, { client: client([stripe, ...more]) });
  await userEvent.type(await screen.findByRole("textbox", { name: "Search" }), "live charges");
  expect(rows()).toEqual(["stripe2 threads, 1 schedule"]);
});

test("one thread stops using it at once after a yes, every thread with its own words", async () => {
  const c = renderScreen(<ConnectionScreen name="stripe" />, { client: client() });
  await userEvent.click(await screen.findByRole("button", { name: "Stop Refund it using it" }));
  expect(screen.getByRole("dialog").textContent).toContain("Stop “Refund it” using stripe?");
  await userEvent.click(screen.getByTestId("confirm-yes"));
  expect(c.sentOf("credentialDisallow")).toEqual([{ name: "stripe", thread: "t2" }]);
  await userEvent.click(screen.getByTestId("revoke-all"));
  expect(screen.getByRole("dialog").textContent).toContain("Schedules keep it.");
  await userEvent.click(screen.getByTestId("confirm-yes"));
  expect(c.sentOf("credentialDisallow")[1]).toEqual({ name: "stripe", thread: "" });
  await waitFor(() => expect(c.sentOf("credentialList").length).toBeGreaterThan(2));
});

test("one more address is saved with the rest; a refusal puts the page back and says why", async () => {
  const c = renderScreen(<ConnectionScreen name="stripe" />, { client: client() });
  await userEvent.type(await screen.findByTestId("conn-hosts"), "Hooks.Stripe.com{Enter}");
  expect(c.sentOf("credentialSet")[0]).toMatchObject({
    name: "stripe",
    hosts: ["api.stripe.com", "hooks.stripe.com"],
    values: [],
  });
  c.fail("credentialSet", "denied", "Only its owner changes it");
  await userEvent.type(screen.getByTestId("conn-hosts"), "x.stripe.com{Enter}");
  await waitFor(() => expect(toast).toHaveBeenCalledWith("Only its owner changes it"));
  expect(screen.queryByText("x.stripe.com")).toBeNull();
});

test("a new value keeps the others, and one that is replaced keeps its name", async () => {
  const c = renderScreen(<ConnectionScreen name="stripe" />, { client: client() });
  await userEvent.click(await screen.findByTestId("conn-add-value"));
  await userEvent.type(screen.getByTestId("conn-key"), "stripe_key");
  await userEvent.type(screen.getByTestId("conn-secret"), "s");
  expect(screen.getByRole("alert").textContent).toBe("STRIPE_KEY is here already.");
  await userEvent.clear(screen.getByTestId("conn-key"));
  await userEvent.type(screen.getByTestId("conn-key"), "webhook");
  await userEvent.click(screen.getByTestId("sheet-primary"));
  expect(c.sentOf("credentialSet")[0].values).toEqual([
    { key: "STRIPE_KEY", value: "" },
    { key: "WEBHOOK", value: "s" },
  ]);
  await waitFor(() => expect(screen.queryByTestId("value-sheet")).toBeNull());
  expect(screen.getByTestId("conn-key-row").textContent).toBe("STRIPE_KEY••••4242");
});

test("a deleted connection leaves the list at once and is gone for good only after the Undo", async () => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
  const c = renderScreen(
    <>
      <ConnectionsScreen />
      <ConnectionScreen name="stripe" />
    </>,
    { client: client() },
  );
  await user.click(await screen.findByTestId("delete"));
  expect(rows()).toEqual(["dbNone yet"]);
  expect(vi.mocked(toast).mock.calls[0]?.slice(0, 2)).toEqual(["Deleted", "Undo"]);
  expect(c.sentOf("credentialRevoke")).toEqual([]);
  await vi.advanceTimersByTimeAsync(5000);
  expect(c.sentOf("credentialRevoke")).toEqual([{ kind: "connection", name: "stripe", delete: true }]);
  vi.useRealTimers();
});

test("a new connection is saved with its values and opens", async () => {
  const user = userEvent.setup();
  const c = renderScreen(<ConnectionsScreen />, { client: client([]) });
  await user.click(await screen.findByTestId("empty-add-connection"));
  const save = screen.getByTestId<HTMLButtonElement>("sheet-primary");
  await user.type(screen.getByTestId("cred-name"), "github");
  await user.type(screen.getByTestId("conn-description"), "Pushes to the shop repo");
  await user.type(screen.getByTestId("conn-key"), "gh_token");
  expect(save.disabled).toBe(true);
  await user.type(screen.getByTestId("conn-secret"), "s3cret");
  await user.type(screen.getByTestId("conn-hosts"), "api.github.com");
  await user.click(save);
  await waitFor(() => expect(location.pathname).toBe("/machines/connections/github"));
  expect(c.sentOf("credentialSet")[0]).toMatchObject({
    kind: "connection",
    name: "github",
    hosts: ["api.github.com"],
    values: [{ key: "GH_TOKEN", value: "s3cret" }],
  });
  expect(screen.queryByTestId("add-credential-sheet")).toBeNull();
});
