import type { Item } from "@app/client";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { closeProjectSettings, projectSettingsOpen } from "../../lib/projectSettings.ts";
import { useToast } from "../../lib/toast.ts";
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
const coordinator = (text: string): Item => ({ ...human(text), author: "coordinator" }) as Item;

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

function Toasts() {
  const t = useToast();
  return <output data-testid="toast">{t?.text}</output>;
}

test("an empty loaded chat shows the new chat with the project's repository and computer", async () => {
  const c = client();
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site()] });
  expect(screen.getByTestId("new-chat-line").textContent).toBe("site · Studio");
  expect(screen.getByTestId("title").textContent).toBe("Site");
  expect(screen.getByTestId("chat-status").textContent).toBe("All quiet");
  await waitFor(() => expect(c.watched.has("chat:p1")).toBe(true));
  expect(c.watched.has("fleet")).toBe(true);
});

test("a chat that has not loaded shows neither the new chat nor messages", () => {
  const c = client();
  c.chats.set("p1", chatView({ loaded: false }));
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site()] });
  expect(screen.queryByTestId("new-chat")).toBeNull();
  expect(screen.getByTestId("feed").textContent).toBe("");
});

test("clicking a first message sends it to the project's chat", async () => {
  const c = client();
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site()] });
  await userEvent.click(screen.getByRole("button", { name: "Run the tests" }));
  await waitFor(() => expect(c.sentOf("chatSend")).toEqual([{ project: "p1", text: "Run the tests" }]));
});

test("typing and pressing Enter sends the trimmed text and clears the field", async () => {
  const user = userEvent.setup();
  const c = client();
  c.chats.set("p1", chatView({ items: [coordinator("Hello there")] }));
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site()] });
  expect(screen.getByTestId("coordinator-message").textContent).toBe("Hello there");
  const field = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Message" });
  await user.type(field, "  ship it  {Enter}");
  await waitFor(() => expect(field.value).toBe(""));
  expect(c.sentOf("chatSend")).toEqual([{ project: "p1", text: "ship it" }]);
});

test("a refused send shows the broker's words as a toast", async () => {
  const c = client().fail("chatSend", "unavailable", "The coordinator is not reachable");
  renderScreen(
    <>
      <Toasts />
      <ChatScreen project="p1" />
    </>,
    { client: c, projects: [site()] },
  );
  await userEvent.click(screen.getByRole("button", { name: "Run the tests" }));
  await waitFor(() =>
    expect(screen.getByTestId("toast").textContent).toBe("The coordinator is not reachable"),
  );
});

test("a view change on the chat stream redraws the feed", async () => {
  const c = client();
  c.chats.set("p1", chatView({ items: [coordinator("First")] }));
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site()] });
  c.chats.set("p1", chatView({ items: [coordinator("First"), human("Second")] }));
  c.emit("chat:p1");
  await screen.findByText("Second");
});

test("while the coordinator's computer is off the status says so and a waiting message says when it sends", () => {
  const c = client();
  c.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio", online: false })] });
  c.chats.set("p1", chatView({ items: [human("Are you there?")] }));
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site()] });
  expect(screen.getByTestId("coordinator-away").textContent).toBe("Studio is offline");
  expect(screen.getByTestId("chat-waits").textContent).toBe("Sends when Studio is back");
});

test("no waiting line when the last message is the coordinator's or the computer is on", () => {
  const c = client();
  c.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio", online: false })] });
  c.chats.set("p1", chatView({ items: [human("Are you there?"), coordinator("Yes")] }));
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site()] });
  expect(screen.queryByTestId("chat-waits")).toBeNull();
});

test("an away project's empty chat offers no first messages", () => {
  const c = client();
  c.fleet = fleetView();
  renderScreen(<ChatScreen project="p1" />, {
    client: c,
    projects: [site({ coordinatorMachine: "", coordinatorState: "away" })],
  });
  expect(screen.getByTestId("new-chat")).toBeTruthy();
  expect(screen.queryByTestId("first-messages")).toBeNull();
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

test("the phone bar opens and closes the threads, opens the project's Settings and goes back to Projects", async () => {
  const user = userEvent.setup();
  history.replaceState(null, "", "/p/p1");
  renderScreen(<ChatScreen project="p1" />, { client: client(), projects: [site()] });
  await user.click(screen.getByTestId("open-threads"));
  expect(location.pathname).toBe("/p/p1/threads");
  await user.click(screen.getByRole("button", { name: "Threads" }));
  expect(location.pathname).toBe("/p/p1");
  await user.click(screen.getByTestId("open-project-settings"));
  expect(projectSettingsOpen()).toBe("p1");
  closeProjectSettings();
  await user.click(screen.getByRole("button", { name: "Projects" }));
  expect(location.pathname).toBe("/");
});

test("the threads button carries a dot while a question is open", () => {
  const c = client();
  history.replaceState(null, "", "/p/p1");
  c.chats.set(
    "p1",
    chatView({
      items: [{ type: "question", id: "q1", tsMs: 0, question: questionVm() }],
      threads: [threadVm()],
    }),
  );
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site()] });
  expect(screen.getByRole("button", { name: "Threads, one asks" })).toBeTruthy();
  expect(screen.getByTestId("status-needs").textContent).toBe("1 needs you");
});

test("wide: the project capsule opens the project's Settings and the threads button hides while the pane is open", async () => {
  const user = userEvent.setup();
  history.replaceState(null, "", "/p/p1/threads");
  renderScreen(<ChatScreen project="p1" pane={<aside data-testid="pane" />} />, {
    client: client(),
    projects: [site()],
    wide: true,
  });
  expect(screen.getByTestId("project-title").textContent).toBe("Site");
  expect(screen.queryByTestId("open-threads")).toBeNull();
  expect(screen.getByTestId("pane")).toBeTruthy();
  expect(screen.queryByTestId("open-project-settings")).toBeNull();
  await user.click(screen.getByTestId("project-name-capsule"));
  expect(projectSettingsOpen()).toBe("p1");
  closeProjectSettings();
});

test("wide with the pane closed keeps the threads button on the chat's bar", () => {
  history.replaceState(null, "", "/p/p1");
  renderScreen(<ChatScreen project="p1" />, { client: client(), projects: [site()], wide: true });
  expect(screen.getByTestId("open-threads").getAttribute("aria-pressed")).toBe("false");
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

test("no model capsule until the settings are loaded", async () => {
  const c = client().fail("settingsGet", "internal", "nope");
  renderScreen(<ChatScreen project="p1" />, { client: c, projects: [site()] });
  await waitFor(() => expect(c.sentOf("settingsGet")).toHaveLength(1));
  expect(screen.queryByTestId("model-capsule")).toBeNull();
});
