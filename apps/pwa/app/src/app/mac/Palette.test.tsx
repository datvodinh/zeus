import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { chatView, threadVm } from "../../test/vm.ts";
import { Palette } from "./Palette.tsx";

const projects = [
  project({ id: "p1", name: "Site", repository: "acme/site" }),
  project({ id: "p2", name: "Billing" }),
];

function show(
  threads: ReturnType<typeof threadVm>[] = [
    threadVm({
      id: "t1",
      project: "p1",
      title: "Fix the login page",
      updatedMs: 10,
      latest: "Reading files",
    }),
    threadVm({ id: "t2", project: "p2", title: "Invoice totals", updatedMs: 30, state: "needs_you" }),
    threadVm({ id: "t3", project: "p1", title: "Login tests", updatedMs: 20, state: "done" }),
  ],
) {
  const client = new FakeClient();
  for (const p of projects)
    client.chats.set(p.id, chatView({ project: p.id, threads: threads.filter((t) => t.project === p.id) }));
  const onClose = vi.fn();
  renderScreen(<Palette onClose={onClose} />, { client, projects, wide: true });
  return onClose;
}
const hits = () => [...document.querySelectorAll(".phit")].map((h) => h.querySelector("b")?.textContent);
const field = () => screen.getByRole("textbox", { name: "Search" });
const lit = () => document.querySelector(".phit.on b")?.textContent;

test("with nothing typed: the newest threads first with their project and state, then every project", () => {
  show();
  expect(hits()).toEqual(["Invoice totals", "Login tests", "Fix the login page", "Site", "Billing"]);
  const [first, , third] = screen.getAllByTestId("search-thread");
  expect(first?.querySelector("small")?.textContent).toBe("Billing · Needs you");
  expect(third?.querySelector("small")?.textContent).toBe("Site · Reading files");
  const [site, billing] = screen.getAllByTestId("search-project");
  expect(site?.querySelector("small")?.textContent).toBe("acme/site");
  expect(billing?.querySelector("small")).toBeNull();
  expect(document.activeElement).toBe(field());
});

test("typing filters threads and projects by name, whatever the case", async () => {
  show();
  await userEvent.type(field(), "  LOGIN ");
  expect(hits()).toEqual(["Fix the login page", "Login tests"]);
  await userEvent.clear(field());
  await userEvent.type(field(), "bill");
  expect(hits()).toEqual(["Billing"]);
});

test("no match says so with what was typed", async () => {
  show();
  await userEvent.type(field(), "zebra");
  expect(hits()).toEqual([]);
  expect(document.querySelector(".pnone")?.textContent).toBe("No results for “zebra”");
});

test("at most eight threads and six projects are listed", () => {
  show(
    Array.from({ length: 12 }, (_, i) =>
      threadVm({ id: `t${i}`, project: "p1", title: `T${i}`, updatedMs: i }),
    ),
  );
  expect(screen.getAllByTestId("search-thread")).toHaveLength(8);
  expect(hits()[0]).toBe("T11");
});

test("Down and Up move the lit row across both groups and stop at the ends; Return opens it", async () => {
  const onClose = show();
  expect(lit()).toBe("Invoice totals");
  await userEvent.type(field(), "{ArrowUp}");
  expect(lit()).toBe("Invoice totals");
  await userEvent.type(field(), "{ArrowDown}{ArrowDown}{ArrowDown}");
  expect(lit()).toBe("Site");
  await userEvent.type(field(), "{ArrowDown}{ArrowDown}{ArrowDown}");
  expect(lit()).toBe("Billing");
  await userEvent.type(field(), "{Enter}");
  expect(location.pathname).toBe("/p/p2");
  expect(onClose).toHaveBeenCalledTimes(1);
});

test("typing puts the lit row back on the first result", async () => {
  show();
  await userEvent.type(field(), "{ArrowDown}{ArrowDown}");
  expect(lit()).toBe("Fix the login page");
  await userEvent.type(field(), "login");
  expect(lit()).toBe("Fix the login page");
  await userEvent.type(field(), "{ArrowDown}{Enter}");
  expect(location.pathname).toBe("/t/t3");
});

test("Return with no result does nothing", async () => {
  const onClose = show();
  await userEvent.type(field(), "zebra{Enter}");
  expect(onClose).not.toHaveBeenCalled();
  expect(location.pathname).toBe("/");
});

test("a click opens a result; hovering lights it", async () => {
  const onClose = show();
  const row = screen.getAllByTestId("search-thread")[1] as HTMLElement;
  await userEvent.hover(row);
  expect(lit()).toBe("Login tests");
  await userEvent.click(row);
  expect(location.pathname).toBe("/t/t3");
  expect(onClose).toHaveBeenCalledTimes(1);
});

test("Escape or a press outside the panel closes; a press inside does not", () => {
  const onClose = show();
  fireEvent.mouseDown(screen.getByTestId("search"));
  expect(onClose).not.toHaveBeenCalled();
  fireEvent.mouseDown(screen.getByTestId("palette"));
  fireEvent.keyDown(window, { key: "Escape" });
  expect(onClose).toHaveBeenCalledTimes(2);
});
