import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { credential } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen, wrapper } from "../../test/render.tsx";
import { CredentialsScreen } from "./CredentialsScreen.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
});

const soon = () => BigInt(Date.now() + 600_000);

function client(
  list = [
    credential({ kind: "github_token", name: "octo" }),
    credential({
      name: "NPM_TOKEN",
      leases: [
        { run: "r1", expiresMs: soon() },
        { run: "r0", expiresMs: 1n },
      ],
    }),
    credential({
      kind: "connection",
      name: "stripe",
      keys: [{ key: "A" }],
      description: "Pay",
    }),
    credential({ kind: "connection", name: "db", keys: [{ key: "A" }, { key: "B" }] }),
    credential({ kind: "vault", name: "odd" }),
  ],
): FakeClient {
  return new FakeClient()
    .on("credentialList", () => ({ case: "credentials", value: { credentials: list } }))
    .on("agentList", () => ({ case: "agents", value: { agents: [] } }));
}

const groups = () =>
  [...screen.getByTestId("credential-list").querySelectorAll(".mh")].map((h) => ({
    head: h.textContent,
    rows: within(h.parentElement as HTMLElement)
      .getAllByTestId("credential-row")
      .map((r) => r.textContent),
  }));

test("accounts come first, then the other credentials, each with its kind and whether it is leased", async () => {
  const c = renderScreen(<CredentialsScreen />, { client: client() });
  await screen.findAllByTestId("credential-row");
  expect(groups()).toEqual([
    { head: "Accounts", rows: ["octoGitHub · Not in use"] },
    {
      head: "Credentials",
      rows: [
        "NPM_TOKENEnvironment variable · Leased to 1",
        "stripeConnection · 1 value · Not in use",
        "dbConnection · 2 values · Not in use",
        "oddvault · Not in use",
      ],
    },
  ]);
  expect(c.sentOf("credentialList")).toEqual([{}]);
});

test("with no credentials the empty scene shows once the list loaded", async () => {
  renderScreen(<CredentialsScreen />, { client: client([]) });
  expect(screen.queryByTestId("credentials-empty")).toBeNull();
  expect((await screen.findByTestId("credentials-empty")).textContent).toBe("No credentials yet");
});

test("on the phone the list has no detail, and a row opens the credential by its key", async () => {
  const user = userEvent.setup();
  renderScreen(<CredentialsScreen />, { client: client() });
  await user.click(await screen.findByRole("button", { name: /stripe/ }));
  expect(location.pathname).toBe("/machines/credentials/connection%3Astripe");
  expect(screen.queryByTestId("credential-detail")).toBeNull();
  expect(screen.getByTestId("title").textContent).toBe("Credentials");
  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/settings");
});

test("on the phone a selected credential is titled by its name, shows its detail, and Back returns to the list", async () => {
  const user = userEvent.setup();
  renderScreen(<CredentialsScreen sel="connection:stripe" />, { client: client() });
  expect((await screen.findByTestId("conn-about")).textContent).toContain("Pay");
  expect(screen.getByTestId("title").textContent).toBe("stripe");
  expect(screen.queryByTestId("add-credential")).toBeNull();
  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/machines/credentials");
});

test("the wide window selects the first credential, and the search narrows list and selection", async () => {
  const user = userEvent.setup();
  renderScreen(<CredentialsScreen />, { client: client(), wide: true });
  const detail = await screen.findByTestId("credential-detail");
  expect(detail.querySelector("b")?.textContent).toBe("octo");
  await user.type(screen.getByLabelText("Search"), "TOK");
  expect(groups()).toEqual([{ head: "Credentials", rows: ["NPM_TOKENEnvironment variable · Leased to 1"] }]);
  expect(screen.getByTestId("credential-detail").querySelector("b")?.textContent).toBe("NPM_TOKEN");
  await user.type(screen.getByLabelText("Search"), "zzz");
  expect(screen.queryByTestId("credential-detail")).toBeNull();
  expect(screen.queryByTestId("credentials-empty")).toBeNull();
});

test("a change made in the detail reloads the list", async () => {
  const user = userEvent.setup();
  const c = renderScreen(<CredentialsScreen sel="env_var:NPM_TOKEN" />, { client: client() });
  await user.click(await screen.findByTestId("revoke-all"));
  await waitFor(() => expect(c.sentOf("credentialList")).toHaveLength(2));
  expect(c.sentOf("credentialRevoke")).toEqual([{ kind: "env_var", name: "NPM_TOKEN", delete: false }]);
});

test("adding a credential walks the three steps, saves it, reloads and opens it", async () => {
  const user = userEvent.setup();
  const c = renderScreen(<CredentialsScreen />, { client: client([]) });
  await user.click(screen.getByTestId("add-credential"));
  await user.click(screen.getByTestId("type-env_var"));
  await user.click(screen.getByTestId("sheet-primary"));
  await user.type(screen.getByTestId("cred-name"), "GH_TOKEN");
  await user.type(screen.getByTestId("cred-value"), "s3cret");
  await user.click(screen.getByTestId("sheet-primary"));
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(location.pathname).toBe("/machines/credentials/env_var%3AGH_TOKEN"));
  expect(c.sentOf("credentialSet")[0]).toMatchObject({
    kind: "env_var",
    name: "GH_TOKEN",
    value: "s3cret",
  });
  expect(screen.queryByTestId("add-credential-sheet")).toBeNull();
  await waitFor(() => expect(c.sentOf("credentialList")).toHaveLength(2));
});

test("a press of the plus outside the page opens the sheet; a count found on opening does not", () => {
  const { Wrap } = wrapper({ client: client() });
  const view = render(<CredentialsScreen adding={4} />, { wrapper: Wrap });
  expect(screen.queryByTestId("add-credential-sheet")).toBeNull();
  view.rerender(<CredentialsScreen adding={5} />);
  expect(screen.getByTestId("add-credential-sheet")).toBeTruthy();
});
