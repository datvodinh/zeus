import type { Item } from "@app/client";
import { cleanup, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { chatView, fleetView, machineVm, questionVm, threadVm } from "../../test/vm.ts";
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

function client(coordinatorAlone = false): FakeClient {
  const c = new FakeClient()
    .on("settingsGet", () => ({
      case: "settings",
      value: {
        coordinatorHosts: [
          { harness: "claude-code", model: "opus" },
          { harness: "codex", model: "" },
        ],
        coordinatorAlone,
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

const show = (c: FakeClient, over: Parameters<typeof site>[0] = {}, wide = true) =>
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site(over)], wide });

test.each([true, false])(
  "while the coordinator's machine is off the chat says so, and a waiting message when it sends (wide %s)",
  (wide) => {
    const c = client();
    c.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio", online: false })] });
    c.chats.set("p1", chatView({ items: [human("Are you there?")] }));
    show(c, {}, wide);
    expect(within(screen.getByTestId("chat-feed")).getByText("Studio is offline")).toBeTruthy();
    expect(screen.queryByTestId("coordinator-away")?.textContent).toBe(
      wide ? "Studio is offline" : undefined,
    );
    expect(screen.getByTestId("chat-waits").textContent).toBe("Sends when Studio is back");
  },
);

test("a restore names the machine it restores on, in the status and under the waiting message", () => {
  const c = client();
  c.fleet = fleetView({
    machines: [
      machineVm({ id: "m1", name: "Studio", online: false }),
      machineVm({ id: "m2", name: "Laptop" }),
    ],
  });
  c.chats.set("p1", chatView({ items: [human("Are you there?")] }));
  show(c, { coordinatorState: "restoring", restoringOn: "m2" });
  expect(screen.getByTestId("coordinator-restoring").textContent).toBe("Restoring on Laptop");
  expect(screen.getByTestId("chat-waits").textContent).toBe("Sends after the restore");
});

test("a move names the machine it goes to in the status", () => {
  const c = client();
  c.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "mac-studio" })] });
  show(c, { coordinatorState: "moving" });
  expect(screen.getByTestId("coordinator-moving").textContent).toBe("Moving to mac-studio");
});

test("the status counts the threads at work, then says where a standby runs, else names the repository", () => {
  const c = client();
  c.fleet = fleetView({
    machines: [machineVm({ id: "m1", name: "Laptop" }), machineVm({ id: "m2", name: "Studio" })],
  });
  show(c);
  expect(screen.getByTestId("chat-status").textContent).toBe("acme/site");
  cleanup();
  show(c, { standbyFor: "m2" });
  expect(screen.getByTestId("coordinator-standby-line").textContent).toBe("On Laptop until Studio is back");
  cleanup();
  c.chats.set(
    "p1",
    chatView({ threads: [threadVm({ active: true }), threadVm({ id: "t2", state: "done" })] }),
  );
  show(c, { standbyFor: "m2" });
  expect(screen.getByTestId("status-working").textContent).toBe("1 thread working");
});

test("a thread that asks you something is not counted at work", () => {
  const c = client();
  const threads = ["t1", "t2"].map((id) => threadVm({ id, active: true }));
  const asks: Item = { type: "question", id: "i1", tsMs: 1, question: questionVm({ thread: "t2" }) };
  c.chats.set("p1", chatView({ threads, items: [asks] }));
  show(c);
  expect(screen.getByTestId("status-working").textContent).toBe("1 thread working");
  cleanup();
  show(c, {}, false);
  expect(screen.getByRole("button", { name: "Threads, 1 working" }).textContent).toBe("1");
});

test("a project lost with its removed machine is read only: the reason and Archive replace the message box", async () => {
  const c = client();
  const reloadProjects = vi.fn();
  history.replaceState(null, "", "/p/p1");
  renderScreen(<ChatScreen project="p1" />, {
    client: c,
    reloadProjects,
    wide: true,
    projects: [
      site({
        name: "Storefront",
        coordinatorMachine: "gone",
        coordinatorState: "away",
        lostWith: "linux-02",
      }),
    ],
  });
  expect(screen.getByTestId("coordinator-lost").textContent).toBe("Its machine was removed");
  expect(screen.getByTestId("chat-lost").textContent).toContain("linux-02 was removed");
  expect(screen.queryByRole("textbox")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Archive Storefront" }));
  await waitFor(() => expect(c.sentOf("projectFlags")).toEqual([{ id: "p1", archived: true }]));
  await waitFor(() => expect(reloadProjects).toHaveBeenCalled());
  expect(location.pathname).toBe("/");
});

test("a chat that can't be read while its machine is off says where its messages are, and offers no first one", () => {
  const c = client();
  c.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio", online: false })] });
  c.chats.set("p1", chatView({ loaded: true }));
  show(c);
  expect(screen.getByTestId("new-chat").textContent).toContain(
    "Its messages are on Studio, which is offline.",
  );
  expect(screen.queryByTestId("first-messages")).toBeNull();
});

test("a chat with nothing in it offers first messages, and one press sends it", async () => {
  const c = client();
  c.chats.set("p1", chatView({ loaded: true }));
  show(c);
  expect(screen.getByTestId("new-chat-line").textContent).toBe("Site");
  expect(screen.queryByTestId("choose-repository")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Run the tests" }));
  await waitFor(() => expect(c.sentOf("chatSend")).toMatchObject([{ project: "p1", text: "Run the tests" }]));
});

test("a project from before repositories is asked for one, with messages in its chat and without", () => {
  const c = client();
  c.chats.set("p1", chatView({ loaded: true }));
  show(c, { repository: "" });
  expect(screen.getByTestId("choose-repository")).toBeTruthy();
  expect(screen.queryByTestId("first-message")).toBeNull();
  cleanup();
  c.chats.set("p1", chatView({ loaded: true, items: [human("Hi")] }));
  show(c, { repository: "" });
  expect(screen.getByTestId("choose-repository")).toBeTruthy();
});

test.each([
  ["the one before steps in", false, [["claude-code", "opus"]]],
  ["nobody steps in where nobody did", true, []],
])("the model by the box names who runs the project; after a pick %s", async (_, alone, next) => {
  const user = userEvent.setup();
  const c = client(alone);
  show(c);
  await user.click(await screen.findByRole("button", { name: "Model: Opus" }));
  const pop = screen.getByRole("dialog", { name: "Model" });
  await user.selectOptions(within(pop).getByLabelText("Agent"), "codex");
  await user.click(await within(pop).findByRole("radio", { name: "Sonnet" }));
  await waitFor(() => expect(c.sentOf("settingsSet")).toHaveLength(1));
  const sent = c.sentOf("settingsSet")[0];
  expect(sent.coordinatorHosts.map((h: { harness: string; model: string }) => [h.harness, h.model])).toEqual([
    ["codex", "sonnet"],
    ...next,
  ]);
  expect(sent.timeZone).toBe("UTC");
  expect(screen.queryByRole("dialog", { name: "Model" })).toBeNull();
});

test("on a phone the model stands in the box, and the plus holds only files", async () => {
  show(client(), {}, false);
  await userEvent.click(await screen.findByRole("button", { name: "Model: Opus" }));
  expect(await screen.findByRole("radio", { name: "Opus", checked: true })).toBeTruthy();
  await userEvent.keyboard("{Escape}");
  await userEvent.click(screen.getByTestId("composer-plus"));
  expect(screen.getAllByRole("menuitem").map((m) => m.textContent)).toEqual([
    "Upload a File",
    "Project Files",
  ]);
});

test("opened from the Inbox it has the way to its threads at the end of the header", async () => {
  renderScreen(<ChatScreen project="p1" inbox={{ ask: null, menu: [] }} />, {
    client: client(),
    projects: [site()],
    wide: true,
  });
  await userEvent.click(await screen.findByRole("button", { name: "Show Threads" }));
  expect(location.pathname).toBe("/p/p1/threads");
});
