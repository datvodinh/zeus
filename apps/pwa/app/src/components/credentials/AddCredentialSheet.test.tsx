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
  expect(screen.queryByTestId("type-connection")).toBeNull();
  expect(screen.queryByTestId("cred-value")).toBeNull();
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
  await waitFor(() => expect(onSaved).toHaveBeenCalledWith("connection:stripe"));
  expect(client.sentOf("credentialSet")).toEqual([
    {
      kind: "connection",
      name: "stripe",
      provider: "",
      value: "",
      expiresMs: 0n,
      machines: [],
      description: "Payments, test mode",
      values: [{ key: "STRIPE_KEY", value: "sk_test" }],
      hosts: ["api.stripe.com", "files.stripe.com"],
      plain: false,
    },
  ]);
  expect(screen.getByTestId("toast").textContent).toBe("Connection saved");
});

async function fill(name = "db") {
  await userEvent.type(screen.getByTestId("cred-name"), name);
  await userEvent.type(screen.getByTestId("conn-description"), "The database");
  await userEvent.type(screen.getByTestId("conn-key"), "DB_PASSWORD");
  await userEvent.type(screen.getByTestId("conn-secret"), "pw");
  await userEvent.click(screen.getByTestId("conn-plain"));
}

test("a connection whose values agents may see sends no hosts", async () => {
  const { client } = show();
  await userEvent.type(screen.getByTestId("conn-hosts"), "db.internal");
  await fill();
  await next();
  await next();
  await waitFor(() => expect(client.sentOf("credentialSet")).toHaveLength(1));
  expect(client.sentOf("credentialSet")[0]).toMatchObject({ kind: "connection", plain: true, hosts: [] });
});

test("the last step limits the computers that may use it, and asks nothing else", async () => {
  const { client } = show();
  await fill();
  await next();
  await userEvent.click(screen.getByRole("switch", { name: "Mini" }));
  expect(screen.getAllByRole("switch").map((s) => s.getAttribute("aria-label"))).toEqual(["Studio", "Mini"]);
  expect(screen.queryByLabelText("Lease length")).toBeNull();
  expect(screen.queryByText("Agents")).toBeNull();
  await next();
  await waitFor(() => expect(client.sentOf("credentialSet")).toHaveLength(1));
  const sent = client.sentOf("credentialSet")[0];
  expect(sent).toMatchObject({ machines: ["Studio"] });
  expect(sent).not.toHaveProperty("agents");
  expect(sent).not.toHaveProperty("leaseS");
});

test("Back keeps what was typed; Cancel on the first step closes without saving", async () => {
  const { client, onClose } = show();
  await fill("X");
  await next();
  await userEvent.click(screen.getByRole("button", { name: "Back" }));
  expect(screen.getByTestId<HTMLInputElement>("cred-name").value).toBe("X");
  expect(screen.getByTestId<HTMLInputElement>("conn-key").value).toBe("DB_PASSWORD");
  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(onClose).toHaveBeenCalledTimes(1);
  expect(client.sentOf("credentialSet")).toEqual([]);
});

test("a refused save is said in the sheet, which stays open for another try", async () => {
  const { onSaved } = show(new FakeClient().fail("credentialSet", "already_exists", "db exists in Dev"));
  await fill();
  await next();
  await next();
  expect(await screen.findByText("db exists in Dev")).toBeTruthy();
  expect(onSaved).not.toHaveBeenCalled();
  expect(primary().disabled).toBe(false);
});
