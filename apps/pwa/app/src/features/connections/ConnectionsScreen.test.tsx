import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { credential } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen, wrapper } from "../../test/render.tsx";
import { ConnectionsScreen } from "./ConnectionsScreen.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
});

function client(
  list = [
    credential({ kind: "github_token", name: "github" }),
    credential({
      name: "stripe",
      keys: [{ key: "A" }],
      description: "\nPayments in test mode\nnever live charges",
      allowed: [{ thread: "t1" }, { thread: "t2" }, { schedule: "s1" }],
    }),
    credential({ name: "db", keys: [{ key: "A" }, { key: "B" }] }),
  ],
): FakeClient {
  return new FakeClient()
    .on("credentialList", () => ({ case: "credentials", value: { credentials: list } }))
    .on("agentList", () => ({ case: "agents", value: { agents: [] } }));
}

const rows = () => screen.getAllByTestId("connection-row").map((r) => r.textContent);

test("the list holds connections only, each with its first line of what it is for and where it is allowed", async () => {
  const c = renderScreen(<ConnectionsScreen />, { client: client() });
  await screen.findAllByTestId("connection-row");
  expect(rows()).toEqual([
    "stripePayments in test modeAllowed in 2 threads · 1 schedule",
    "dbNot allowed anywhere yet",
  ]);
  expect(screen.queryByText("Accounts")).toBeNull();
  expect(c.sentOf("credentialList")).toEqual([{}]);
});

test("with no connections the empty scene shows once the list loaded, with its line and Add Connection", async () => {
  const user = userEvent.setup();
  renderScreen(<ConnectionsScreen />, {
    client: client([credential({ kind: "github_token", name: "github" })]),
  });
  expect(screen.queryByTestId("connections-empty")).toBeNull();
  const empty = await screen.findByTestId("connections-empty");
  expect(empty.textContent).toContain("No connections yet");
  expect(empty.textContent).toContain("A connection is an outside system your agents use");
  await user.click(screen.getByTestId("empty-add-connection"));
  expect(screen.getByTestId("add-credential-sheet")).toBeTruthy();
});

test("on the phone the list has no detail, and a row opens the connection by its name", async () => {
  const user = userEvent.setup();
  renderScreen(<ConnectionsScreen />, { client: client() });
  await user.click(await screen.findByRole("button", { name: /stripe/ }));
  expect(location.pathname).toBe("/machines/connections/stripe");
  expect(screen.queryByTestId("connection-detail")).toBeNull();
  expect(screen.getByTestId("title").textContent).toBe("Connections");
  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/machines");
});

test("on the phone a selected connection is titled by its name, shows its page, and Back returns to the list", async () => {
  const user = userEvent.setup();
  renderScreen(<ConnectionsScreen sel="stripe" />, { client: client() });
  expect((await screen.findByTestId("conn-about")).textContent).toContain("Payments in test mode");
  expect(screen.getByTestId("title").textContent).toBe("stripe");
  expect(screen.queryByTestId("add-connection")).toBeNull();
  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/machines/connections");
});

test("the wide window selects the first connection, and the search narrows by name and what it is for", async () => {
  const user = userEvent.setup();
  renderScreen(<ConnectionsScreen />, { client: client(), wide: true });
  const detail = await screen.findByTestId("connection-detail");
  expect(detail.querySelector("b")?.textContent).toBe("stripe");
  await user.type(screen.getByLabelText("Search"), "db");
  expect(rows()).toEqual(["dbNot allowed anywhere yet"]);
  await user.clear(screen.getByLabelText("Search"));
  await user.type(screen.getByLabelText("Search"), "live charges");
  expect(rows()).toHaveLength(1);
  await user.type(screen.getByLabelText("Search"), "zzz");
  expect(screen.queryByTestId("connection-detail")).toBeNull();
  expect(screen.queryByTestId("connections-empty")).toBeNull();
});

test("a revoke made on the page reloads the list", async () => {
  const user = userEvent.setup();
  const c = renderScreen(<ConnectionsScreen sel="stripe" />, { client: client() });
  await user.click(await screen.findByTestId("revoke-all"));
  await user.click(screen.getByTestId("confirm-revoke-all-yes"));
  await waitFor(() => expect(c.sentOf("credentialList")).toHaveLength(2));
  expect(c.sentOf("credentialDisallow")).toEqual([{ name: "stripe", thread: "" }]);
});

test("adding a connection walks the two steps, saves it, reloads and opens it", async () => {
  const user = userEvent.setup();
  const c = renderScreen(<ConnectionsScreen />, { client: client([]) });
  await user.click(screen.getByTestId("add-connection"));
  await user.type(screen.getByTestId("cred-name"), "github");
  await user.type(screen.getByTestId("conn-description"), "Pushes to the shop repo");
  await user.type(screen.getByTestId("conn-key"), "GH_TOKEN");
  await user.type(screen.getByTestId("conn-secret"), "s3cret");
  await user.type(screen.getByTestId("conn-hosts"), "api.github.com");
  await user.click(screen.getByTestId("sheet-primary"));
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(location.pathname).toBe("/machines/connections/github"));
  expect(c.sentOf("credentialSet")[0]).toMatchObject({
    kind: "connection",
    name: "github",
    values: [{ key: "GH_TOKEN", value: "s3cret" }],
  });
  expect(screen.queryByTestId("add-credential-sheet")).toBeNull();
  await waitFor(() => expect(c.sentOf("credentialList")).toHaveLength(2));
});

test("a press of the plus outside the page opens the sheet; a count found on opening does not", () => {
  const { Wrap } = wrapper({ client: client() });
  const view = render(<ConnectionsScreen adding={4} />, { wrapper: Wrap });
  expect(screen.queryByTestId("add-credential-sheet")).toBeNull();
  view.rerender(<ConnectionsScreen adding={5} />);
  expect(screen.getByTestId("add-credential-sheet")).toBeTruthy();
});
