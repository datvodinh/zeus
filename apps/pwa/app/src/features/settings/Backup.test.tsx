import { phrase, RequestError } from "@app/client";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { hideToast, useToast } from "../../lib/toast.ts";
import { at } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { Backup } from "./Backup.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  phrase: { make: vi.fn(), publicKey: vi.fn() },
}));

const words = "legal winner thank year wave sausage worth useful legal winner thank yellow";

beforeEach(() => {
  vi.mocked(phrase.make).mockReset().mockReturnValue(words);
  vi.mocked(phrase.publicKey).mockReset().mockReturnValue("PUBLIC");
});
afterEach(() => {
  hideToast();
  vi.useRealTimers();
});

function Said() {
  return <output data-testid="said">{useToast()?.text}</output>;
}

type Kept = { project: string; atMs?: bigint; waitsFor?: string };

function show(start: { publicKey?: string; backups?: Kept[] } = {}, refuse = "") {
  let key = start.publicKey ?? "";
  const client = new FakeClient()
    .on("backupList", () => ({ case: "backups", value: { publicKey: key, backups: start.backups ?? [] } }))
    .on("backupKeySet", ({ publicKey }: { publicKey: string }) => {
      if (refuse) throw new RequestError("denied", refuse);
      key = publicKey;
      return undefined;
    });
  client.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio" })] });
  renderScreen(
    <>
      <Backup />
      <Said />
    </>,
    { client, projects: [project({ id: "p1", name: "Site" })] },
  );
  return client;
}

test("turning it on sends only the public half, then shows the twelve words once", async () => {
  const client = show();
  await userEvent.click(await screen.findByTestId("backup-on"));
  const list = await screen.findByTestId("phrase-words");
  expect(client.sentOf("backupKeySet")).toEqual([{ publicKey: "PUBLIC" }]);
  expect(JSON.stringify(client.sent)).not.toContain("legal");
  expect([...list.children].map((li) => li.textContent)).toEqual(
    words.split(" ").map((w, i) => `${i + 1}${w}`),
  );
  await userEvent.click(screen.getByTestId("phrase-saved"));
  expect(screen.queryByTestId("phrase-sheet")).toBeNull();
  expect(await screen.findByTestId("backup-list")).toBeTruthy();
});

test("a broker that refuses the key shows no words and stays off", async () => {
  show({}, "Backups need object storage");
  await userEvent.click(await screen.findByTestId("backup-on"));
  await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("Backups need object storage"));
  expect(screen.queryByTestId("phrase-sheet")).toBeNull();
  expect(screen.getByTestId("backup-off")).toBeTruthy();
});

test("each project says when it was backed up, or the machine it waits for", async () => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(at(2026, 3, 10, 12));
  show({
    publicKey: "pk",
    backups: [
      { project: "p1", atMs: BigInt(at(2026, 3, 9, 15)) },
      { project: "p2", waitsFor: "m1" },
      { project: "p3", waitsFor: "gone" },
    ],
  });
  const rows = await screen.findAllByTestId("backup-row");
  expect(rows.map((r) => r.textContent)).toEqual(["SiteYesterday 15:00", "p2Waits for Studio", "p3Waits"]);
});

test("a new phrase asks once more in its own row before it replaces the old one", async () => {
  const client = show({ publicKey: "pk" });
  const row = await screen.findByTestId("backup-new-phrase");
  await userEvent.click(row);
  expect(row.textContent).toBe("Replace the Phrase");
  expect(client.sentOf("backupKeySet")).toEqual([]);
  await userEvent.click(row);
  await screen.findByTestId("phrase-sheet");
  expect(client.sentOf("backupKeySet")).toEqual([{ publicKey: "PUBLIC" }]);
  expect(row.textContent).toBe("New Recovery Phrase");
});

test("turning it off asks once more, then sends an empty key", async () => {
  const client = show({ publicKey: "pk" });
  const off = await screen.findByTestId("backup-turn-off");
  await userEvent.click(off);
  expect(off.textContent).toBe("Turn Off for Every Project");
  expect(client.sentOf("backupKeySet")).toEqual([]);
  await userEvent.click(off);
  expect(await screen.findByTestId("backup-off")).toBeTruthy();
  expect(client.sentOf("backupKeySet")).toEqual([{ publicKey: "" }]);
});

test("a refused turn-off is said and backup stays on", async () => {
  show({ publicKey: "pk" }, "Confirm with your passkey");
  const off = await screen.findByTestId("backup-turn-off");
  await userEvent.click(off);
  await userEvent.click(off);
  await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("Confirm with your passkey"));
  expect(screen.getByTestId("backup-list")).toBeTruthy();
});
