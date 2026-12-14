import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { machine } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { MachineAbout } from "./MachineAbout.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
});

afterEach(() => {
  vi.useRealTimers();
});

const GB = 2n ** 30n;
type M = Parameters<typeof machine>[0];

function show(over: M = {}, client = new FakeClient()) {
  let current = machine(over);
  client.on("machineList", () => ({
    case: "machines",
    value: { machines: [machine({ id: "other" }), current] },
  }));
  renderScreen(<MachineAbout id="m1" />, { client });
  return {
    client,
    user: userEvent.setup(),
    set: (next: M) => {
      current = machine(next);
    },
  };
}

const cells = (testId: string) =>
  [...screen.getByTestId(testId).querySelectorAll(".mcell")].map((c) => c.textContent);

test("a computer the broker does not list shows nothing", async () => {
  const client = new FakeClient().on("machineList", () => ({ case: "machines", value: { machines: [] } }));
  renderScreen(<MachineAbout id="m1" />, { client });
  await waitFor(() => expect(client.sentOf("machineList")).toHaveLength(1));
  expect(screen.queryByTestId("machine-system")).toBeNull();
});

test("System shows the platform, the daemon's version and that an online computer is seen now", async () => {
  show({ os: "linux", arch: "amd64", version: "1.4.2" });
  await screen.findByTestId("machine-system");
  expect(cells("machine-system")).toEqual(["Operating SystemLinux · amd64", "Daemon1.4.2", "Last SeenNow"]);
});

test("System shows the fingerprint the computer printed while it paired, after the daemon", async () => {
  show({ os: "linux", arch: "amd64", version: "1.4.2", fingerprint: "K7QF 2MXD 9RTA" });
  await screen.findByTestId("machine-system");
  expect(cells("machine-system")).toEqual([
    "Operating SystemLinux · amd64",
    "Daemon1.4.2",
    "FingerprintK7QF 2MXD 9RTA",
    "Last SeenNow",
  ]);
});

test("the labels are words and only the version and the fingerprint are mono", async () => {
  show({ os: "windows", arch: "amd64", version: "1.4.2", fingerprint: "K7QF 2MXD 9RTA" });
  await screen.findByTestId("machine-system");
  const group = screen.getByTestId("machine-system");
  expect([...group.querySelectorAll(".mono")].map((e) => e.textContent)).toEqual(["1.4.2", "K7QF 2MXD 9RTA"]);
  expect(cells("machine-system")[0]).toBe("Operating SystemWindows · amd64");
});

test("an offline computer shows how long ago it was seen, or Never, and an unknown daemon", async () => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(10 * 3_600_000);
  const { set, client } = show({ online: false, lastSeenMs: BigInt(7 * 3_600_000), arch: "" });
  await screen.findByTestId("machine-system");
  expect(cells("machine-system")).toEqual(["Operating SystemmacOS", "DaemonUnknown", "Last Seen3h"]);
  set({ online: false });
  act(() => client.emit("fleet"));
  await waitFor(() => expect(cells("machine-system")[2]).toBe("Last SeenNever"));
});

test.each([
  [{ editor: true, online: true }, true],
  [{ editor: true, online: false }, false],
  [{ editor: false, online: true }, false],
])("Open VS Code for %j is offered: %s", async (over, offered) => {
  const { user } = show(over);
  await screen.findByTestId("machine-system");
  expect(screen.queryByTestId("machine-editor") !== null).toBe(offered);
  if (offered) {
    await user.click(screen.getByTestId("machine-editor"));
    expect(location.pathname).toBe("/machines/m1/editor");
  }
});

test("a daemon that reports no hardware shows no Hardware group", async () => {
  show({ hardware: { cpu: "", cores: 8 } });
  await screen.findByTestId("machine-system");
  expect(screen.queryByTestId("machine-hardware")).toBeNull();
});

test("Hardware shows the processor, graphics, and load meters while the computer is online", async () => {
  show({
    hardware: { cpu: "M3 Max", cores: 16, gpu: "Apple GPU", memoryBytes: 32n * GB, diskBytes: 2000n * GB },
    load: { cpu: 0.256, memory: 0.5, diskFreeBytes: 500n * GB },
  });
  await screen.findByTestId("machine-hardware");
  const hw = screen.getByTestId("machine-hardware");
  expect(hw.textContent).toContain("ProcessorM3 Max · 16 cores");
  expect(hw.textContent).toContain("GraphicsApple GPU");
  expect(hw.textContent).toContain("26%");
  expect(hw.textContent).toContain("50% of 32 GB");
  expect(hw.textContent).toContain("500 GB free of 2.0 TB");
});

test("an offline computer, or one with no reading, shows plain sizes instead of meters", async () => {
  show({
    online: false,
    hardware: { cpu: "Xeon", cores: 0, memoryBytes: 8n * GB, diskBytes: 256n * GB },
    load: { cpu: 0.9, memory: 0.9, diskFreeBytes: 10n * GB },
  });
  await screen.findByTestId("machine-hardware");
  expect(cells("machine-hardware")).toEqual(["ProcessorXeon", "Memory8.0 GB", "Disk256 GB"]);
});

test("a reading the daemon could not take (negative) is left out", async () => {
  show({
    hardware: { cpu: "Xeon", memoryBytes: 16n * GB, diskBytes: 100n * GB },
    load: { cpu: -1, memory: -1, diskFreeBytes: 0n },
  });
  await screen.findByTestId("machine-hardware");
  expect(cells("machine-hardware")).toEqual(["ProcessorXeon", "Memory16 GB", "Disk100 GB"]);
});

test.each([
  [
    { harness: "claude-code", state: "yes", kind: "subscription", account: "dana@example.com", plan: "Pro" },
    "Claude CodeSubscription · dana@example.com · Pro",
  ],
  [{ harness: "codex", state: "yes", kind: "api_key" }, "CodexAPI key"],
  [{ harness: "opencode", state: "no" }, "OpenCodeNot signed in"],
  [{ harness: "mystery", state: "" }, "mysteryNot known until it runs"],
])("the sign-in %j reads %s", async (signIn, want) => {
  show({ signIns: [signIn] });
  expect((await screen.findByTestId(`signin-${signIn.harness}`)).textContent).toBe(want);
});

test("a computer that reported no sign-ins shows no Signed in group", async () => {
  show();
  await screen.findByTestId("machine-system");
  expect(screen.queryByTestId("machine-signins")).toBeNull();
});

test("the description saves only when changed, and Cancel puts the saved words back", async () => {
  const { client, user } = show({ description: "Builds" });
  const box = await screen.findByTestId<HTMLTextAreaElement>("machine-description");
  expect(box.value).toBe("Builds");
  expect(screen.queryByTestId("machine-description-save")).toBeNull();
  await user.type(box, "  ");
  expect(screen.queryByTestId("machine-description-save")).toBeNull();
  await user.type(box, "and tests");
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  expect(box.value).toBe("Builds");
  await user.clear(box);
  await user.type(box, "Runs the tests");
  await user.click(screen.getByTestId("machine-description-save"));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "update", description: "Runs the tests" },
  ]);
  await waitFor(() => expect(client.sentOf("machineList")).toHaveLength(2));
});

test("a label is added on Enter or on leaving the field, and sent with the ones already there", async () => {
  const { client, user } = show({ labels: ["team=web"] });
  const add = await screen.findByTestId<HTMLInputElement>("machine-label-add");
  await user.type(add, " gpu=yes {Enter}");
  expect(add.value).toBe("");
  expect(screen.getAllByTestId("machine-label").map((l) => l.textContent)).toEqual(["team=web×", "gpu=yes×"]);
  await user.type(add, "zone=eu");
  fireEvent.blur(add);
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "update", labels: { labels: ["team=web", "gpu=yes"] } },
    { machine: "m1", decision: "update", labels: { labels: ["team=web", "gpu=yes", "zone=eu"] } },
  ]);
});

test.each(["gpu", "=yes", " =x", "a b"])(
  "the label %j is refused with a hint and kept in the field",
  async (text) => {
    const { client, user } = show();
    const add = await screen.findByTestId<HTMLInputElement>("machine-label-add");
    await user.type(add, `${text}{Enter}`);
    expect(vi.mocked(toast).mock.calls.every(([m]) => m === "A label is key=value")).toBe(true);
    expect(client.sentOf("machineDecide")).toEqual([]);
    expect(screen.queryAllByTestId("machine-label")).toHaveLength(0);
  },
);

test("an empty field and a label already there send nothing", async () => {
  const { client, user } = show({ labels: ["team=web"] });
  const add = await screen.findByTestId<HTMLInputElement>("machine-label-add");
  await user.type(add, "   {Enter}");
  await user.type(add, "team=web{Enter}");
  expect(client.sentOf("machineDecide")).toEqual([]);
  expect(toast).not.toHaveBeenCalled();
});

test("removing a label sends the rest", async () => {
  const { client, user } = show({ labels: ["team=web", "gpu=yes"] });
  await user.click(await screen.findByRole("button", { name: "Remove team=web" }));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "update", labels: { labels: ["gpu=yes"] } },
  ]);
  expect(screen.getAllByTestId("machine-label").map((l) => l.textContent)).toEqual(["gpu=yes×"]);
});

test("a refused label change is told and the saved labels come back", async () => {
  const client = new FakeClient().fail("machineDecide", "denied", "Too many labels");
  const { user } = show({ labels: ["team=web"] }, client);
  await user.click(await screen.findByRole("button", { name: "Remove team=web" }));
  await waitFor(() => expect(toast).toHaveBeenCalledWith("Too many labels"));
  await waitFor(() =>
    expect(screen.getAllByTestId("machine-label").map((l) => l.textContent)).toEqual(["team=web×"]),
  );
});

test("the page asks again when the fleet changes and every 15 seconds, and watches the fleet while shown", async () => {
  vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
  const { client } = show();
  await screen.findByTestId("machine-system");
  expect([...client.watched.keys()]).toEqual(["fleet"]);
  act(() => client.emit("chat:p1"));
  expect(client.sentOf("machineList")).toHaveLength(1);
  act(() => client.emit("fleet"));
  expect(client.sentOf("machineList")).toHaveLength(2);
  act(() => void vi.advanceTimersByTime(15_000));
  expect(client.sentOf("machineList")).toHaveLength(3);
});
