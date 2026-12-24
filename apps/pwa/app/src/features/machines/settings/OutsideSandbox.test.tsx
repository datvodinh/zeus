import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../../lib/toast.ts";
import { FakeClient } from "../../../test/fakeClient.ts";
import { renderScreen } from "../../../test/render.tsx";
import { machineVm } from "../../../test/vm.ts";
import { OutsideSandbox } from "./OutsideSandbox.tsx";

vi.mock("../../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => vi.mocked(toast).mockClear());

function show(on: boolean, client = new FakeClient()) {
  renderScreen(<OutsideSandbox m={machineVm({ name: "box", hostScripts: on })} />, { client });
  return { client, user: userEvent.setup(), toggle: screen.getByRole("switch") };
}

test("on asks first, and Cancel sends nothing", async () => {
  const { client, user, toggle } = show(false);
  await user.click(toggle);
  expect(screen.getByRole("dialog").textContent).toContain("Let scripts run outside the sandbox on box?");
  await user.click(screen.getByTestId("outside-cancel"));
  expect(screen.queryByTestId("outside-sheet")).toBeNull();
  expect(client.sentOf("machineDecide")).toEqual([]);
});

test("a refusal stays on the sheet", async () => {
  const { user, toggle } = show(false, new FakeClient().fail("machineDecide", "internal", "No database"));
  await user.click(toggle);
  await user.click(screen.getByTestId("outside-continue"));
  await waitFor(() => expect(screen.getByTestId("outside-sheet").textContent).toContain("No database"));
});

test("off is sent at once, and a refusal is told in a toast", async () => {
  const { client, user, toggle } = show(
    true,
    new FakeClient().fail("machineDecide", "internal", "No database"),
  );
  await user.click(toggle);
  expect(screen.queryByTestId("outside-sheet")).toBeNull();
  await waitFor(() => expect(toast).toHaveBeenCalledWith("No database"));
  expect(client.sentOf("machineDecide")).toMatchObject([{ decision: "update", hostScripts: false }]);
});
