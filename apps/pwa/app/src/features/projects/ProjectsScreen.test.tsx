import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { chatView, threadVm } from "../../test/vm.ts";
import { ProjectsScreen } from "./ProjectsScreen.tsx";

const projects = [project({ id: "p1", name: "Site" }), project({ id: "p2", name: "Billing" })];

function show(threads: Record<string, ReturnType<typeof threadVm>[]> = {}) {
  const client = new FakeClient();
  for (const [p, ts] of Object.entries(threads)) client.chats.set(p, chatView({ project: p, threads: ts }));
  const onNewProject = vi.fn();
  renderScreen(<ProjectsScreen onNewProject={onNewProject} />, { client, projects });
  return { client, onNewProject };
}
const cards = () => screen.getAllByTestId("project-card");
const status = (i: number) => cards()[i]?.querySelector("small")?.textContent;

test("one card per project in the list's order, each watching its chat", () => {
  const { client } = show();
  expect(cards().map((c) => c.querySelector("b")?.textContent)).toEqual(["Site", "Billing"]);
  expect([...client.watched.keys()]).toEqual(["chat:p1", "chat:p2"]);
  expect(status(0)).toBe("Idle");
});

test("the status line counts what works and what needs you, and the badge shows the latter", () => {
  show({
    p1: [
      threadVm({ id: "a", state: "working" }),
      threadVm({ id: "b", state: "working" }),
      threadVm({ id: "c", state: "needs_you" }),
      threadVm({ id: "d", state: "done", updatedMs: Date.now() }),
    ],
    p2: [threadVm({ id: "e", state: "needs_you" })],
  });
  expect(status(0)).toBe("2 working · 1 needs you");
  expect(cards()[0]?.querySelector(".badge")?.textContent).toBe("1");
  expect(status(1)).toBe("1 needs you");
});

test("with nothing live, what was done in the last day is counted; older work is idle", () => {
  const now = Date.now();
  show({
    p1: [
      threadVm({ id: "a", state: "done", updatedMs: now - 3_600_000 }),
      threadVm({ id: "b", state: "done", updatedMs: now - 90_000_000 }),
    ],
    p2: [
      threadVm({ id: "c", state: "done", updatedMs: now - 90_000_000 }),
      threadVm({ id: "d", state: "failed" }),
    ],
  });
  expect(status(0)).toBe("1 done today");
  expect(cards()[0]?.querySelector(".badge")).toBeNull();
  expect(status(1)).toBe("Idle");
});

test("the strip shows at most three working threads", () => {
  show({ p1: ["a", "b", "c", "d"].map((id) => threadVm({ id, state: "working", active: true })) });
  const strip = cards()[0]?.querySelectorAll(".scr") ?? [];
  expect(strip).toHaveLength(3);
  expect([...strip].every((s) => s.childElementCount === 1)).toBe(true);
  expect(status(0)).toBe("4 working");
});

test("a thread that starts working shows on its card without a reload", async () => {
  const { client } = show();
  client.chats.set("p2", chatView({ project: "p2", threads: [threadVm({ state: "working" })] }));
  client.emit("chat:p2");
  await waitFor(() => expect(status(1)).toBe("1 working"));
});

test("a card opens its project; the bar opens Settings and New Project", async () => {
  const { onNewProject } = show();
  await userEvent.click(within(cards()[1] as HTMLElement).getByText("Billing"));
  expect(location.pathname).toBe("/p/p2");
  await userEvent.click(screen.getByTestId("open-settings"));
  expect(location.pathname).toBe("/settings");
  await userEvent.click(screen.getByTestId("new-project-phone"));
  expect(onNewProject).toHaveBeenCalledTimes(1);
});

test("the search field sits under the title; typing swaps the cards for what matches; search focuses it", async () => {
  const client = new FakeClient();
  renderScreen(<ProjectsScreen onNewProject={() => {}} search />, { client, projects });
  const field = screen.getByRole("textbox", { name: "Search" });
  expect(document.activeElement).toBe(field);
  await userEvent.type(field, "bill");
  expect(screen.queryAllByTestId("project-card")).toHaveLength(0);
  expect(screen.getAllByTestId("search-project").map((x) => x.textContent)).toEqual(["Billing"]);
});
