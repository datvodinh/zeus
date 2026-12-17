import type { Item } from "@app/client";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { chatView, fleetView, machineVm } from "../../test/vm.ts";
import { ChatScreen } from "./ChatScreen.tsx";

const site = (over: Parameters<typeof project>[0] = {}) =>
  project({ repository: "acme/site", repos: ["acme/site"], coordinatorMachine: "m1", ...over });

const human = (text: string): Item => ({
  type: "message",
  id: `m-${text}`,
  tsMs: 1,
  author: "human",
  authorName: "You",
  text,
  threadRefs: [],
  approvalRefs: [],
  outputs: [],
  files: [],
  artifacts: [],
  thread: "",
  threadTitle: "",
});

function client(): FakeClient {
  const c = new FakeClient()
    .on("settingsGet", () => ({
      case: "settings",
      value: {
        coordinatorHosts: [
          { harness: "claude-code", model: "opus" },
          { harness: "codex", model: "" },
        ],
        timeZone: "UTC",
      },
    }))
    .on("modelsList", () => ({
      case: "models",
      value: {
        models: [
          { id: "opus", name: "Opus" },
          { id: "sonnet", name: "Sonnet", isDefault: true },
        ],
      },
    }));
  c.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio" })] });
  return c;
}

test("while the coordinator's computer is off the status says so and a waiting message says when it sends", () => {
  const c = client();
  c.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio", online: false })] });
  c.chats.set("p1", chatView({ items: [human("Are you there?")] }));
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site()] });
  expect(screen.getByTestId("coordinator-away").textContent).toBe("Studio is offline");
  expect(screen.getByTestId("chat-waits").textContent).toBe("Sends when Studio is back");
});

test("a restore names the computer it restores on, in the status and under the waiting message", () => {
  const c = client();
  c.fleet = fleetView({
    machines: [
      machineVm({ id: "m1", name: "Studio", online: false }),
      machineVm({ id: "m2", name: "Laptop" }),
    ],
  });
  c.chats.set("p1", chatView({ items: [human("Are you there?")] }));
  renderScreen(<ChatScreen project="p1" />, {
    client: c,
    projects: [site({ coordinatorState: "restoring", restoringOn: "m2" })],
  });
  expect(screen.getByTestId("coordinator-restoring").textContent).toBe("Restoring on Laptop");
  expect(screen.getByTestId("chat-waits").textContent).toBe("Sends after the restore");
});

test("a move names the computer it goes to in the status", () => {
  const c = client();
  c.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "mac-studio" })] });
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site({ coordinatorState: "moving" })] });
  expect(screen.getByTestId("coordinator-moving").textContent).toBe("Moving to mac-studio");
});

test("a coordinator on its standby says where it runs until its home is back", () => {
  const c = client();
  c.fleet = fleetView({
    machines: [machineVm({ id: "m1", name: "Laptop" }), machineVm({ id: "m2", name: "Studio" })],
  });
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site({ standbyFor: "m2" })] });
  expect(screen.getByTestId("coordinator-standby-line").textContent).toBe("On Laptop until Studio is back");
});

test("a project lost with its removed computer is read only: the reason and Archive replace the composer", async () => {
  const c = client();
  const reloadProjects = vi.fn();
  renderScreen(<ChatScreen project="p1" />, {
    client: c,
    reloadProjects,
    projects: [
      site({
        name: "Storefront",
        coordinatorMachine: "gone",
        coordinatorState: "away",
        lostWith: "linux-02",
      }),
    ],
  });
  expect(screen.getByTestId("coordinator-lost").textContent).toBe("Its computer was removed");
  expect(screen.getByTestId("chat-lost").textContent).toContain(
    "linux-02 was removed and kept no copy of Storefront. What is here is all that is left; nothing can run in it.",
  );
  expect(screen.queryByRole("textbox")).toBeNull();
  await userEvent.click(screen.getByTestId("chat-lost-archive"));
  expect(screen.getByTestId("chat-lost-archive").textContent).toBe("Archive Storefront");
  await waitFor(() => expect(c.sentOf("projectFlags")).toEqual([{ id: "p1", archived: true }]));
  await waitFor(() => expect(reloadProjects).toHaveBeenCalled());
});

test("a project without its repository shows the banner over the chat", () => {
  renderScreen(<ChatScreen project="p1" />, { client: client(), projects: [site({ repository: "" })] });
  expect(screen.getByTestId("choose-repository")).toBeTruthy();
});

test("the model capsule names the coordinator's model and a pick puts that agent first in its order", async () => {
  const user = userEvent.setup();
  const c = client();
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site()] });
  const capsule = await screen.findByRole("button", { name: "Model: Opus" });
  await user.click(capsule);
  const pop = screen.getByRole("dialog", { name: "Model" });
  await user.selectOptions(within(pop).getByLabelText("Agent"), "codex");
  await waitFor(() => expect(within(pop).getByText("Sonnet. Codex chooses.")).toBeTruthy());
  await user.click(within(pop).getByRole("button", { name: "Sonnet" }));
  await waitFor(() => expect(c.sentOf("settingsSet")).toHaveLength(1));
  const sent = c.sentOf("settingsSet")[0];
  expect(sent.coordinatorHosts.map((h: { harness: string; model: string }) => [h.harness, h.model])).toEqual([
    ["codex", "sonnet"],
    ["claude-code", "opus"],
  ]);
  expect(sent.timeZone).toBe("UTC");
  await waitFor(() => expect(c.sentOf("settingsGet")).toHaveLength(2));
  expect(screen.queryByRole("dialog", { name: "Model" })).toBeNull();
});
