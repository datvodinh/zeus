import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { chatView, threadVm } from "../../test/vm.ts";
import { ProjectSearch } from "./ProjectSearch.tsx";

function show(focus = false): FakeClient {
  const c = new FakeClient();
  c.chats.set(
    "p1",
    chatView({
      threads: [
        threadVm({ id: "t1", title: "Fix the Login page", state: "needs_you", reason: "Needs a token" }),
        threadVm({ id: "t2", title: "Write docs", goal: "Explain the login flow" }),
      ],
    }),
  );
  c.chats.set("p2", chatView({ project: "p2", threads: [threadVm({ id: "t3", title: "Login metrics" })] }));
  return renderScreen(
    <ProjectSearch focus={focus}>
      <p data-testid="cards">cards</p>
    </ProjectSearch>,
    {
      client: c,
      projects: [project({ id: "p1", name: "Site" }), project({ id: "p2", name: "Login service" })],
    },
  );
}

const field = () => screen.getByRole("textbox", { name: "Search" });

test("the field is always shown over the page, which shows until something is typed (or only spaces)", async () => {
  show();
  expect(field()).toBeTruthy();
  expect(field()).not.toBe(document.activeElement);
  expect(screen.getByTestId("cards")).toBeTruthy();
  await userEvent.type(field(), "   ");
  expect(screen.getByTestId("cards")).toBeTruthy();
  expect(screen.queryByTestId("search-project")).toBeNull();
});

test("focus puts the cursor in the field (the address /search)", () => {
  show(true);
  expect(document.activeElement).toBe(field());
});

test("finds projects by name and threads of every project by title or goal, whatever the case", async () => {
  const c = show();
  await userEvent.type(field(), " LOGIN ");
  expect(screen.queryByTestId("cards")).toBeNull();
  expect(screen.getAllByTestId("search-project").map((x) => x.textContent)).toEqual(["Login service"]);
  expect(screen.getAllByTestId("search-thread").map((x) => x.textContent)).toEqual([
    "Fix the Login pageSiteNeeds a token",
    "Write docsSiteWorking",
    "Login metricsSiteWorking",
  ]);
  expect([...c.watched.keys()].toSorted()).toEqual(["chat:p1", "chat:p2"]);
});

test("a query that matches nothing says so", async () => {
  show();
  await userEvent.type(field(), "zzz");
  expect(screen.queryByTestId("search-project")).toBeNull();
  expect(screen.queryByTestId("search-thread")).toBeNull();
  expect(screen.getByTestId("search-empty").textContent).toBe("No results for “zzz”");
});

test("at most twenty threads are listed, as on the iPhone", async () => {
  const c = new FakeClient();
  c.chats.set(
    "p1",
    chatView({ threads: Array.from({ length: 40 }, (_, i) => threadVm({ id: `t${i}`, title: `Job ${i}` })) }),
  );
  renderScreen(<ProjectSearch>{null}</ProjectSearch>, { client: c });
  await userEvent.type(field(), "job");
  expect(screen.getAllByTestId("search-thread")).toHaveLength(20);
});

test("a result opens its project or its thread; Clear empties the field and shows the page again", async () => {
  const user = userEvent.setup();
  show();
  await user.type(field(), "login");
  await user.click(screen.getByTestId("search-project"));
  expect(location.pathname).toBe("/p/p2");
  await user.click(screen.getByRole("button", { name: /Login metrics/ }));
  expect(location.pathname).toBe("/t/t3");
  await user.click(screen.getByRole("button", { name: "Clear Search" }));
  expect((field() as HTMLInputElement).value).toBe("");
  expect(screen.getByTestId("cards")).toBeTruthy();
});

test("messages from the chats and files from every project follow, as the palette finds them", async () => {
  const c = new FakeClient().on("filesSearch", () => ({
    case: "fileSearch",
    value: {
      names: [{ project: "p1", path: "refunds.csv", name: "refunds.csv", kind: "file", size: 10n }],
      lines: [],
    },
  }));
  c.chats.set(
    "p1",
    chatView({
      items: [
        {
          type: "message",
          id: "m1",
          tsMs: 1,
          author: "coordinator",
          authorName: "",
          text: "Refunds are out",
        },
      ] as never,
    }),
  );
  renderScreen(
    <ProjectSearch>
      <p>cards</p>
    </ProjectSearch>,
    { client: c, projects: [project({ id: "p1", name: "Site" })] },
  );
  await userEvent.type(field(), "refunds");
  expect((await screen.findByTestId("search-file")).textContent).toContain("refunds.csv");
  expect(screen.getByTestId("search-message").textContent).toContain("Refunds are out");
  expect(screen.queryByTestId("search-empty")).toBeNull();
  await userEvent.click(screen.getByTestId("search-message"));
  expect(location.pathname).toBe("/p/p1");
});
