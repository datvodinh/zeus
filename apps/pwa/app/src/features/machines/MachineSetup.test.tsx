import { act, screen, waitFor } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { machine } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { MachineSetup } from "./MachineSetup.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

const service = {
  key: "service",
  title: "It won't come back after a reboot",
  text: "Run this once on this computer to start it with your login:",
  command: "curl -fsSL https://zeus.acme.com/v1/install.sh | sh -s -- --service",
};

function show(setup: (typeof service)[]) {
  let current = setup;
  const client = new FakeClient().on("machineList", () => ({
    case: "machines",
    value: { machines: [machine({ id: "other", setup: [service] }), machine({ setup: current })] },
  }));
  renderScreen(<MachineSetup id="m1" />, { client });
  return {
    client,
    set: (next: (typeof service)[]) => {
      current = next;
    },
  };
}

test("a computer with nothing left shows no group, and the group goes when the list empties", async () => {
  const { client, set } = show([service]);
  await screen.findByTestId("machine-setup");
  expect([...client.watched.keys()]).toEqual(["fleet"]);
  set([]);
  act(() => client.emit("fleet"));
  await waitFor(() => expect(screen.queryByTestId("machine-setup")).toBeNull());
});
