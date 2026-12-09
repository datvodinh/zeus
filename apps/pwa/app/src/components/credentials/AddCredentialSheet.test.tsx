import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { AddCredentialSheet } from "./AddCredentialSheet.tsx";

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

function show(client = new FakeClient()) {
  client.on("agentList", () => ({ case: "agents", value: { agents: [{ harness: "codex" }] } }));
  client.fleet = fleetView({
    machines: [machineVm({ name: "Studio" }), machineVm({ id: "m2", name: "Mini" })],
  });
  const onClose = vi.fn();
  const onSaved = vi.fn();
  renderScreen(
    <>
      <AddCredentialSheet onClose={onClose} onSaved={onSaved} />
      <Toasts />
    </>,
    { client },
  );
  return { client, onClose, onSaved };
}
const primary = () => screen.getByTestId<HTMLButtonElement>("sheet-primary");
const next = () => userEvent.click(primary());

test("a connection: its description, values and hosts go as fields of their own, never as one value", async () => {
  const { client, onSaved } = show();
  expect(screen.getByTestId("type-connection").getAttribute("aria-checked")).toBe("true");
  await next();
  expect(primary().disabled).toBe(true);
  await userEvent.type(screen.getByTestId("cred-name"), " stripe ");
  await userEvent.type(screen.getByTestId("conn-description"), " Payments, test mode ");
  await userEvent.type(screen.getByTestId("conn-key"), "stripe_key");
  await userEvent.type(screen.getByTestId("conn-secret"), " sk_test ");
  expect(primary().disabled).toBe(true);
  await userEvent.type(screen.getByTestId("conn-hosts"), "API.stripe.com, files.stripe.com");
  expect(primary().disabled).toBe(false);
  await next();
  expect(primary().textContent).toBe("Save Connection");
  await next();
  await waitFor(() => expect(onSaved).toHaveBeenCalledWith("connection:stripe:dev"));
  expect(client.sentOf("credentialSet")).toEqual([
    {
      kind: "connection",
      name: "stripe",
      env: "dev",
      provider: "",
      value: "",
      expiresMs: 0n,
      machines: [],
      agents: [],
      leaseS: 3600,
      askEachTime: false,
      description: "Payments, test mode",
      values: [{ key: "STRIPE_KEY", value: "sk_test" }],
      hosts: ["api.stripe.com", "files.stripe.com"],
      plain: false,
    },
  ]);
  expect(screen.getByTestId("toast").textContent).toBe("Connection saved");
});

test("a connection whose values agents may see sends no hosts", async () => {
  const { client } = show();
  await next();
  await userEvent.type(screen.getByTestId("cred-name"), "db");
  await userEvent.type(screen.getByTestId("conn-description"), "The database");
  await userEvent.type(screen.getByTestId("conn-key"), "DB_PASSWORD");
  await userEvent.type(screen.getByTestId("conn-secret"), "pw");
  await userEvent.type(screen.getByTestId("conn-hosts"), "db.internal");
  await userEvent.click(screen.getByTestId("conn-plain"));
  await next();
  await next();
  await waitFor(() => expect(client.sentOf("credentialSet")).toHaveLength(1));
  expect(client.sentOf("credentialSet")[0]).toMatchObject({ plain: true, hosts: [] });
});

test("an environment variable in production: the value is hidden until shown, and sent as it is", async () => {
  const { client, onSaved } = show();
  await userEvent.click(screen.getByRole("tab", { name: "Prod" }));
  await userEvent.click(screen.getByTestId("type-env_var"));
  await next();
  expect(screen.getByTestId("cred-name").getAttribute("placeholder")).toBe("GITHUB_TOKEN");
  await userEvent.type(screen.getByTestId("cred-name"), "NPM_TOKEN");
  expect(primary().disabled).toBe(true);
  const value = screen.getByTestId<HTMLInputElement>("cred-value");
  await userEvent.type(value, "abc 123");
  expect(value.type).toBe("password");
  await userEvent.click(screen.getByRole("button", { name: "Show" }));
  expect(value.type).toBe("text");
  await userEvent.click(screen.getByRole("button", { name: "Hide" }));
  expect(value.type).toBe("password");
  await next();
  expect(primary().textContent).toBe("Save Credential");
  await next();
  await waitFor(() => expect(onSaved).toHaveBeenCalledWith("env_var:NPM_TOKEN:prod"));
  expect(client.sentOf("credentialSet")[0]).toMatchObject({
    kind: "env_var",
    name: "NPM_TOKEN",
    env: "prod",
    value: "abc 123",
    description: "",
    values: [],
    hosts: [],
    plain: false,
  });
  expect(screen.getByTestId("toast").textContent).toBe("Credential saved");
});

test("a login sends the username and password as two lines", async () => {
  const { client } = show();
  await userEvent.click(screen.getByTestId("type-login"));
  await next();
  await userEvent.type(screen.getByTestId("cred-name"), "portal");
  await userEvent.type(screen.getByLabelText("Username"), "sam");
  await userEvent.type(screen.getByTestId("cred-value"), "hunter2");
  await next();
  await next();
  await waitFor(() => expect(client.sentOf("credentialSet")[0]?.value).toBe("sam\nhunter2"));
});

test("an SSH key is pasted into a text area", async () => {
  const { client } = show();
  await userEvent.click(screen.getByTestId("type-ssh_key"));
  await next();
  await userEvent.type(screen.getByTestId("cred-name"), "deploy");
  const key = screen.getByTestId("cred-value");
  expect(key.tagName).toBe("TEXTAREA");
  await userEvent.type(key, "-----BEGIN-----{Enter}abc");
  await next();
  await next();
  await waitFor(() => expect(client.sentOf("credentialSet")[0]?.value).toBe("-----BEGIN-----\nabc"));
});

test("the last step limits who can lease it", async () => {
  const { client } = show();
  await userEvent.click(screen.getByTestId("type-env_var"));
  await next();
  await userEvent.type(screen.getByTestId("cred-name"), "X");
  await userEvent.type(screen.getByTestId("cred-value"), "v");
  await next();
  await userEvent.click(screen.getByRole("switch", { name: "Mini" }));
  await userEvent.selectOptions(screen.getByLabelText("Lease length"), "900");
  await userEvent.click(screen.getByRole("switch", { name: "Ask each time" }));
  await next();
  await waitFor(() => expect(client.sentOf("credentialSet")).toHaveLength(1));
  expect(client.sentOf("credentialSet")[0]).toMatchObject({
    machines: ["Studio"],
    agents: [],
    leaseS: 900,
    askEachTime: true,
  });
});

test("Back keeps what was typed; Cancel on the first step closes without saving", async () => {
  const { client, onClose } = show();
  await userEvent.click(screen.getByTestId("type-env_var"));
  await next();
  await userEvent.type(screen.getByTestId("cred-name"), "X");
  await userEvent.click(screen.getByRole("button", { name: "Back" }));
  expect(screen.getByTestId("type-env_var").getAttribute("aria-checked")).toBe("true");
  await next();
  expect(screen.getByTestId<HTMLInputElement>("cred-name").value).toBe("X");
  await userEvent.click(screen.getByRole("button", { name: "Back" }));
  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(onClose).toHaveBeenCalledTimes(1);
  expect(client.sentOf("credentialSet")).toEqual([]);
});

test("a refused save is said in the sheet, which stays open for another try", async () => {
  const { onSaved } = show(
    new FakeClient().fail("credentialSet", "already_exists", "NPM_TOKEN exists in Dev"),
  );
  await userEvent.click(screen.getByTestId("type-env_var"));
  await next();
  await userEvent.type(screen.getByTestId("cred-name"), "NPM_TOKEN");
  await userEvent.type(screen.getByTestId("cred-value"), "v");
  await next();
  await next();
  expect(await screen.findByText("NPM_TOKEN exists in Dev")).toBeTruthy();
  expect(onSaved).not.toHaveBeenCalled();
  expect(primary().disabled).toBe(false);
});
