import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { credential } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { ConnectionAbout } from "./ConnectionAbout.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
});

const stripe = (over: Parameters<typeof credential>[0] = {}) =>
  credential({
    kind: "connection",
    name: "stripe",
    provider: "stripe",
    machines: ["Studio"],
    description: "Stripe, test mode",
    hosts: ["api.stripe.com", "files.stripe.com"],
    keys: [
      { key: "STRIPE_API_KEY", hint: "9f2c" },
      { key: "STRIPE_WEBHOOK", hint: "" },
    ],
    ...over,
  });

// The page's header holds Edit Connection; here a button stands in for it.
function WithEdit({ c, onChanged }: { c: ReturnType<typeof stripe>; onChanged: () => void }) {
  const [editing, setEditing] = useState(false);
  return (
    <>
      <button type="button" onClick={() => setEditing(true)} data-testid="conn-edit">
        Edit Connection
      </button>
      <ConnectionAbout c={c} editing={editing} setEditing={setEditing} onChanged={onChanged} />
    </>
  );
}

function show(c = stripe(), client = new FakeClient()) {
  const onChanged = vi.fn();
  renderScreen(<WithEdit c={c} onChanged={onChanged} />, { client });
  return { client, onChanged, user: userEvent.setup() };
}

test("shows what the connection is for, each variable with only a hint of its value, and its hosts", () => {
  show();
  expect(screen.getByTestId("conn-about").textContent).toBe("What it is forStripe, test mode");
  expect(screen.getAllByTestId("conn-key-row").map((r) => r.textContent)).toEqual([
    "STRIPE_API_KEY••••9f2c",
    "STRIPE_WEBHOOK••••",
  ]);
  expect(screen.getByTestId("conn-where").textContent).toBe("Where it is usedapi.stripe.comfiles.stripe.com");
});

test("a connection with no hosts shows no Where it is used row", () => {
  show(stripe({ hosts: [] }));
  expect(screen.queryByTestId("conn-where")).toBeNull();
  expect(screen.queryByText(/Agents see the values/)).toBeNull();
});

test("Edit starts from the stored description, variables and hosts, with every value empty", async () => {
  const { user } = show();
  await user.click(screen.getByTestId("conn-edit"));
  const sheet = within(screen.getByTestId("edit-connection"));
  expect(sheet.getByTestId<HTMLTextAreaElement>("conn-description").value).toBe("Stripe, test mode");
  expect(sheet.getAllByTestId<HTMLInputElement>("conn-key").map((i) => i.value)).toEqual([
    "STRIPE_API_KEY",
    "STRIPE_WEBHOOK",
  ]);
  expect(sheet.getAllByTestId<HTMLInputElement>("conn-secret").map((i) => [i.value, i.placeholder])).toEqual([
    ["", "Kept (••••9f2c)"],
    ["", "Kept"],
  ]);
  expect(sheet.getByTestId<HTMLInputElement>("conn-hosts").value).toBe("api.stripe.com, files.stripe.com");
  expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(false);
});

test("saving sends the trimmed description, kept values empty, new ones filled, and the hosts split", async () => {
  const { client, onChanged, user } = show();
  await user.click(screen.getByTestId("conn-edit"));
  await user.type(screen.getByTestId("conn-description"), " only ");
  await user.type(screen.getAllByTestId("conn-secret")[1] as HTMLElement, " whsec_1 ");
  await user.click(screen.getByTestId("conn-add-value"));
  expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(true);
  await user.type(screen.getAllByTestId("conn-key")[2] as HTMLElement, "stripe_region");
  await user.type(screen.getAllByTestId("conn-secret")[2] as HTMLElement, "eu");
  await user.clear(screen.getByTestId("conn-hosts"));
  await user.type(screen.getByTestId("conn-hosts"), "API.Stripe.com,  eu.stripe.com");
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
  expect(client.sentOf("credentialSet")).toEqual([
    {
      kind: "connection",
      name: "stripe",
      provider: "stripe",
      value: "",
      expiresMs: 0n,
      machines: ["Studio"],
      description: "Stripe, test mode only",
      values: [
        { key: "STRIPE_API_KEY", value: "" },
        { key: "STRIPE_WEBHOOK", value: "whsec_1" },
        { key: "STRIPE_REGION", value: "eu" },
      ],
      hosts: ["api.stripe.com", "eu.stripe.com"],
    },
  ]);
  expect(toast).toHaveBeenCalledWith("Connection saved");
  expect(screen.queryByTestId("edit-connection")).toBeNull();
});

test("clearing the hosts still saves, with none sent and no plain", async () => {
  const { client, user } = show();
  await user.click(screen.getByTestId("conn-edit"));
  expect(screen.queryByTestId("conn-plain")).toBeNull();
  await user.clear(screen.getByTestId("conn-hosts"));
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(client.sentOf("credentialSet")).toHaveLength(1));
  const sent = client.sentOf("credentialSet")[0];
  expect(sent).toMatchObject({ hosts: [] });
  expect(sent).not.toHaveProperty("plain");
});

test.each([
  [
    "an empty description",
    async (u: ReturnType<typeof userEvent.setup>) => u.clear(screen.getByTestId("conn-description")),
  ],
  [
    "no values at all",
    async (u: ReturnType<typeof userEvent.setup>) => {
      await u.click(screen.getByRole("button", { name: "Remove STRIPE_API_KEY" }));
      await u.click(screen.getByRole("button", { name: "Remove STRIPE_WEBHOOK" }));
    },
  ],
])("Save is disabled with %s", async (_, breakIt) => {
  const { user } = show();
  await user.click(screen.getByTestId("conn-edit"));
  await breakIt(user);
  expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(true);
});

test("a refused save shows the broker's reason and keeps the sheet open", async () => {
  const client = new FakeClient().fail("credentialSet", "invalid", "A host is not a domain");
  const { onChanged, user } = show(stripe(), client);
  await user.click(screen.getByTestId("conn-edit"));
  await user.click(screen.getByTestId("sheet-primary"));
  expect((await screen.findByText("A host is not a domain")).className).toBe("err");
  expect(screen.getByTestId("edit-connection")).toBeTruthy();
  expect(onChanged).not.toHaveBeenCalled();
  expect(toast).not.toHaveBeenCalled();
});

test("Cancel closes the sheet without saving", async () => {
  const { client, user } = show();
  await user.click(screen.getByTestId("conn-edit"));
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  expect(screen.queryByTestId("edit-connection")).toBeNull();
  expect(client.sent).toEqual([]);
});
