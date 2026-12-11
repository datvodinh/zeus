import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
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
const autologin = {
  key: "autologin",
  title: "It waits for a login after a reboot",
  text: "Turn on automatic login: System Settings > Users & Groups > Automatically log in as. This needs an administrator, once.",
  command: "",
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

test("each item says what happens and what to do, with Copy only where there is a command", async () => {
  show([service, autologin]);
  const group = await screen.findByTestId("machine-setup");
  expect(group.textContent).toContain("Finish Setup");
  expect(screen.getByTestId("setup-service").textContent).toContain(
    service.title + service.text + service.command,
  );
  expect(screen.getByTestId("setup-autologin").textContent).toBe(autologin.title + autologin.text);
  expect(screen.queryByTestId("setup-autologin-command")).toBeNull();
  expect(screen.getByText("Checked when the computer starts and every hour after.")).toBeTruthy();
});

test("Copy puts the command on the clipboard and runs nothing", async () => {
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, "writeText");
  const { client } = show([service]);
  await screen.findByTestId("setup-service");
  await user.click(screen.getByTestId("copy"));
  expect(write).toHaveBeenCalledWith(service.command);
  await waitFor(() => expect(toast).toHaveBeenCalledWith("Copied"));
  expect(client.sentOf("machineList")).toHaveLength(1);
});

test("a computer with nothing left shows no group, and the group goes when the list empties", async () => {
  const { client, set } = show([service]);
  await screen.findByTestId("machine-setup");
  expect([...client.watched.keys()]).toEqual(["fleet"]);
  set([]);
  act(() => client.emit("fleet"));
  await waitFor(() => expect(screen.queryByTestId("machine-setup")).toBeNull());
});
