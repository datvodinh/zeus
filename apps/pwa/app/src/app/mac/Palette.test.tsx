import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { takeSeed } from "../../lib/threadSeed.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { messageItem } from "../../test/feedItems.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { chatView, threadVm } from "../../test/vm.ts";
import { Palette } from "./Palette.tsx";

const projects = [project({ id: "p1", name: "Site" }), project({ id: "p2", name: "Billing" })];

const threads = [
  threadVm({ id: "t1", project: "p1", title: "Fix the login page", updatedMs: 10, active: true }),
  threadVm({ id: "t2", project: "p2", title: "Invoice totals", updatedMs: 30 }),
  threadVm({ id: "t3", project: "p1", title: "Login tests", updatedMs: 20, state: "done" }),
];

function show(client = new FakeClient()) {
  for (const p of projects)
    client.chats.set(
      p.id,
      chatView({
        project: p.id,
        threads: threads.filter((t) => t.project === p.id),
        items:
          p.id === "p2" ? [messageItem({ id: "m1", author: "human", text: "The invoice\nis sent" })] : [],
      }),
    );
  const onClose = vi.fn();
  renderScreen(<Palette project="p2" onClose={onClose} />, { client, projects, wide: true });
  return { client, onClose };
}

const field = () => screen.getByRole("textbox", { name: "Search" });
const names = () => [...document.querySelectorAll(".lrow .t-strong")].map((b) => b.textContent);
const lit = () => document.querySelector(".lrow.on .t-strong")?.textContent;

test("before you type it lists the projects and the first places", () => {
  show();
  expect(names()).toEqual(["Site", "Billing", "Inbox", "Agenda", "Machines"]);
  expect(lit()).toBe("Site");
});

test("Down and Up move the lit row and stop at the ends; typing starts again at the first; Return opens it", async () => {
  const { onClose } = show();
  await userEvent.type(field(), "{ArrowUp}");
  expect(lit()).toBe("Site");
  await userEvent.type(field(), "{ArrowDown}{ArrowDown}{ArrowDown}{ArrowDown}{ArrowDown}{ArrowDown}");
  expect(lit()).toBe("Machines");
  await userEvent.type(field(), "login");
  expect(names()).toEqual(["Login tests", "Fix the login page", "New thread"]);
  expect(lit()).toBe("Login tests");
  await userEvent.type(field(), "{ArrowDown}{Enter}");
  expect(location.pathname).toBe("/t/t1");
  expect(onClose).toHaveBeenCalledTimes(1);
});

test("the row under the pointer is the lit one, and a click opens it", async () => {
  const { onClose } = show();
  const row = screen.getAllByTestId("search-place")[0] as HTMLElement;
  await userEvent.hover(row);
  expect(lit()).toBe("Inbox");
  await userEvent.click(row);
  expect(location.pathname).toBe("/inbox");
  expect(onClose).toHaveBeenCalledTimes(1);
});

test("Escape or a press outside closes; a press inside does not", () => {
  const { onClose } = show();
  fireEvent.pointerDown(screen.getByTestId("search"));
  expect(onClose).not.toHaveBeenCalled();
  fireEvent.pointerDown(document.querySelector(".palbox > .dim") as Element);
  fireEvent.keyDown(window, { key: "Escape" });
  expect(onClose).toHaveBeenCalledTimes(2);
});

test("typed: threads, then messages, then files from every project; what matches is marked", async () => {
  const { client } = show(
    new FakeClient().on("filesSearch", () => ({
      case: "fileSearch",
      value: {
        names: [{ project: "p1", path: "outputs/invoice-plan.md", name: "invoice-plan.md", kind: "file" }],
        lines: [
          { project: "p2", path: "notes/todo.md", line: 7, snippet: "  invoice the rest ", ranges: [] },
        ],
      },
    })),
  );
  await userEvent.type(field(), "invoice");
  await waitFor(() => expect(screen.getAllByTestId("search-file")).toHaveLength(2));
  const rows = [...document.querySelectorAll(".lrow")].map((r) => (r as HTMLElement).dataset.testid);
  expect(rows).toEqual(["search-thread", "search-message", "search-file", "search-file", "search-new"]);
  expect(names().slice(0, 4)).toEqual([
    "Invoice totals",
    "The invoice is sent",
    "invoice-plan.md",
    "todo.md",
  ]);
  expect(screen.getByTestId("search-message").textContent).toContain("You, in Billing");
  expect(screen.getAllByTestId("search-file")[1]?.textContent).toContain("Line 7");
  expect(screen.getAllByTestId("search-thread")[0]?.querySelector(".hit")?.textContent).toBe("Invoice");
  expect(client.sentOf("filesSearch")).toEqual([{ project: "", query: "invoice", limit: 20 }]);
  await userEvent.click(screen.getAllByTestId("search-file")[0] as HTMLElement);
  expect(location.pathname).toBe("/p/p1/file/outputs%2Finvoice-plan.md");
});

test("the last row starts a thread in the open project with the words you typed", async () => {
  show();
  await userEvent.type(field(), "rebuild the menu{Enter}");
  expect(location.pathname).toBe("/p/p2/threads/new");
  expect(takeSeed().words).toBe("rebuild the menu");
});
