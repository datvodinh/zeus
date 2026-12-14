import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { MachineEditorScreen } from "./MachineEditorScreen.tsx";

function client(): FakeClient {
  const c = new FakeClient();
  c.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio" })] });
  return c;
}

test("opens the editor on the worker's work folder, titled with the worker's name", async () => {
  const c = client().on("editorOpen", () => ({
    case: "editorSession",
    value: { url: "https://editor.example/s/abc" },
  }));
  renderScreen(<MachineEditorScreen id="m1" />, { client: c });
  expect(screen.getByTestId("title").textContent).toBe("Studio");
  expect(screen.getByTestId("editor-starting").textContent).toBe("Starting the editor…");
  const frame = await screen.findByTestId("editor-frame");
  expect(frame.getAttribute("src")).toBe("https://editor.example/s/abc");
  expect(frame.getAttribute("referrerpolicy")).toBe("no-referrer");
  expect(c.sentOf("editorOpen")).toEqual([{ machine: "m1", project: "", thread: "", threads: [] }]);
});

test("a worker the fleet does not know is titled Machine, and Back returns to its page", async () => {
  const user = userEvent.setup();
  renderScreen(<MachineEditorScreen id="m9" />, { client: client() });
  expect(screen.getByTestId("title").textContent).toBe("Machine");
  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/machines/m9");
});

test("a refused editor shows the reason, and Try Again asks once more", async () => {
  const user = userEvent.setup();
  const c = client().fail("editorOpen", "unavailable", "The worker is asleep");
  renderScreen(<MachineEditorScreen id="m1" />, { client: c });
  expect((await screen.findByTestId("editor-error")).textContent).toContain("The worker is asleep");
  c.on("editorOpen", () => ({ case: "editorSession", value: { url: "https://editor.example/s/2" } }));
  await user.click(screen.getByRole("button", { name: "Try Again" }));
  expect((await screen.findByTestId("editor-frame")).getAttribute("src")).toBe("https://editor.example/s/2");
  expect(c.sentOf("editorOpen")).toHaveLength(2);
});
