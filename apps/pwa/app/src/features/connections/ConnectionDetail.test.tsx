import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { credential } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { ConnectionDetail } from "./ConnectionDetail.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
});

const stripe = (over: Parameters<typeof credential>[0] = {}) =>
  credential({
    name: "stripe",
    description: "Payments in test mode",
    keys: [{ key: "STRIPE_API_KEY", hint: "4f2a" }],
    allowed: [
      {
        thread: "t1",
        project: "p1",
        projectName: "Billing web",
        title: "Fix refund rounding",
        running: true,
      },
      { thread: "t2", project: "p1", projectName: "Billing web", title: "Webhook retries" },
      { schedule: "s1", project: "p1", projectName: "Billing web", title: "Weekly payout report" },
    ],
    ...over,
  });

function show(c: ReturnType<typeof credential>) {
  const client = new FakeClient();
  client.fleet = fleetView({
    machines: [machineVm({ name: "Studio" }), machineVm({ id: "m2", name: "Mini" })],
  });
  const onChanged = vi.fn();
  renderScreen(<ConnectionDetail c={c} onChanged={onChanged} />, { client });
  return { client, onChanged, user: userEvent.setup() };
}

const value = (label: string) =>
  screen.getByText(label, { selector: ".mcell > span:first-child" }).parentElement?.querySelector(".v")
    ?.textContent;

test("Allowed in lists the threads, then the schedules, with Running on the one a run holds now", () => {
  show(stripe());
  const threads = screen.getAllByTestId("allowed-thread").map((r) => r.textContent);
  expect(threads[0]).toContain("Fix refund rounding");
  expect(threads[0]).toContain("Billing web · thread · allowed");
  expect(threads[0]).toContain("Running");
  expect(threads[1]).not.toContain("Running");
  expect(screen.getByTestId("allowed-schedule").textContent).toContain("Weekly payout report");
  expect(screen.queryByTestId("allowed-none")).toBeNull();
  expect(screen.queryByText(/lease/i)).toBeNull();
  expect(screen.queryByTestId("meter")).toBeNull();
});

test("a connection no thread has says how it comes to be allowed, and offers no Revoke Everywhere", () => {
  show(stripe({ allowed: [] }));
  expect(screen.getByTestId("allowed-none").textContent).toContain(
    "A thread asks you the first time it needs it",
  );
  expect(screen.queryByTestId("revoke-all")).toBeNull();
  expect(screen.getByTestId("delete")).toBeTruthy();
});

test("Revoke in a thread asks once, then takes it from that thread only and reloads", async () => {
  const { client, onChanged, user } = show(stripe());
  await user.click(screen.getAllByTestId("revoke-thread")[1] as HTMLElement);
  expect(screen.getByTestId("confirm-revoke").textContent).toContain("Revoke stripe in “Webhook retries”?");
  expect(client.sentOf("credentialDisallow")).toEqual([]);
  await user.click(screen.getByTestId("confirm-revoke-yes"));
  await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
  expect(client.sentOf("credentialDisallow")).toEqual([{ name: "stripe", thread: "t2" }]);
  expect(toast).toHaveBeenCalledWith("Connection revoked");
});

test("Cancel asks nothing of the broker", async () => {
  const { client, user } = show(stripe());
  await user.click(screen.getByTestId("revoke-all"));
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  expect(screen.queryByTestId("confirm-revoke-all")).toBeNull();
  expect(client.sentOf("credentialDisallow")).toEqual([]);
});

test("a schedule's row opens the schedule, where its connections are saved", async () => {
  const { user } = show(stripe());
  await user.click(screen.getByTestId("allowed-schedule"));
  expect(location.pathname).toBe("/p/p1/schedules/s1");
});

test("Delete Connection says what it ends, then deletes it and goes back to the list", async () => {
  const { client, user } = show(stripe());
  await user.click(screen.getByTestId("delete"));
  expect(screen.getByTestId("confirm-delete").textContent).toContain(
    "2 threads lose it, 1 schedule no longer names it, and its values are deleted from the vault.",
  );
  await user.click(screen.getByTestId("confirm-delete-yes"));
  await waitFor(() => expect(location.pathname).toBe("/machines/connections"));
  expect(client.sentOf("credentialRevoke")).toEqual([{ kind: "connection", name: "stripe", delete: true }]);
  expect(toast).toHaveBeenCalledWith("Connection deleted");
});

test("its computers read All for no limits, else the computers by name", () => {
  show(stripe());
  expect(value("May be used on")).toBe("All");
});

test("limits are listed: computers by name", () => {
  show(stripe({ machines: ["Studio", "Mini"] }));
  expect(value("May be used on")).toBe("Studio, Mini");
});

test("Computers opens the scope sheet; saving closes it and reloads", async () => {
  const { client, onChanged, user } = show(stripe({ machines: ["Studio"] }));
  await user.click(screen.getByTestId("scope-machines"));
  expect(screen.getByRole("dialog", { name: "stripe" })).toBeTruthy();
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(client.sentOf("credentialSet")).toHaveLength(1);
});
