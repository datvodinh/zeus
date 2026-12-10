import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { useOpenFile } from "../../lib/fileOpen.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { FileSearch, snippet } from "./FileSearch.tsx";

function client() {
  return new FakeClient().on("filesSearch", ({ project }: { project: string }) => ({
    case: "fileSearch",
    value: {
      names: [{ path: "outputs/acct.md", name: "acct.md", kind: "file", project: project || "p2" }],
      lines: [
        {
          project: project || "p2",
          path: "memory/knowledge.md",
          line: 4,
          snippet: "never refund from acct_9Qa",
          ranges: [{ start: 18, end: 22 }],
        },
      ],
    },
  }));
}

test("a snippet bolds its matches", () => {
  const { container } = render(
    <p>{snippet({ snippet: "a acct b", ranges: [{ start: 2, end: 6 }] } as never)}</p>,
  );
  expect(container.innerHTML).toBe("<p>a <b>acct</b> b</p>");
});

test("finds names and lines in the project; a line opens the file there", async () => {
  const user = userEvent.setup();
  const c = client();
  const seen: unknown[] = [];
  function Spy() {
    seen.push(useOpenFile());
    return null;
  }
  renderScreen(
    <>
      <FileSearch project="p1" onClose={() => {}} />
      <Spy />
    </>,
    { client: c },
  );
  expect(screen.getByTestId("search-token").textContent).toBe("Site");
  await user.type(screen.getByRole("textbox", { name: "Search" }), "acct");
  const hit = await screen.findByTestId("search-file-line", {}, { timeout: 2000 });
  expect(hit.textContent).toContain("Memory · line 4");
  expect(hit.querySelector("b")?.textContent).toBe("acct");
  expect(screen.getByTestId("search-file").textContent).toContain("Outputs");
  expect(c.sentOf("filesSearch").at(-1)).toEqual({ project: "p1", query: "acct", limit: 20 });
  await user.click(hit);
  expect(seen.at(-1)).toMatchObject({ project: "p1", path: "memory/knowledge.md", line: 4 });
});

test("backspacing the token searches every project and names each hit's project", async () => {
  const user = userEvent.setup();
  const c = client();
  renderScreen(<FileSearch project="p1" onClose={() => {}} />, {
    client: c,
    projects: [project(), project({ id: "p2", name: "Billing web" })],
  });
  const field = screen.getByRole("textbox", { name: "Search" });
  await user.click(field);
  await user.keyboard("{Backspace}");
  expect(screen.queryByTestId("search-token")).toBeNull();
  await user.type(field, "acct");
  await waitFor(
    () => expect(c.sentOf("filesSearch").at(-1)).toEqual({ project: "", query: "acct", limit: 20 }),
    {
      timeout: 2000,
    },
  );
  expect((await screen.findByTestId("search-file-line")).textContent).toContain(
    "Billing web · Memory · line 4",
  );
});

test("nothing found says so", async () => {
  const c = new FakeClient().on("filesSearch", () => ({
    case: "fileSearch",
    value: { names: [], lines: [] },
  }));
  renderScreen(<FileSearch project="p1" onClose={() => {}} />, { client: c });
  await userEvent.type(screen.getByRole("textbox", { name: "Search" }), "zzz");
  expect(await screen.findByText("No results for “zzz”", {}, { timeout: 2000 })).toBeTruthy();
});
