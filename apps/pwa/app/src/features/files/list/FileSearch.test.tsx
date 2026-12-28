import { renderHook, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { useOpenedFile } from "../../../lib/fileOpen.ts";
import { FakeClient } from "../../../test/fakeClient.ts";
import { file } from "../../../test/files.ts";
import { renderScreen } from "../../../test/render.tsx";
import { FileSearch } from "./FileSearch.tsx";

test("names come first, then the lines with the word marked, and a line opens the file there", async () => {
  const c = new FakeClient().on("filesSearch", () => ({
    case: "fileSearch",
    value: {
      names: [file("outputs/acct.md")],
      lines: [
        {
          path: "memory/knowledge.md",
          line: 4,
          snippet: "never refund from acct_9Qa",
          ranges: [{ start: 18, end: 22 }],
        },
      ],
    },
  }));
  renderScreen(<FileSearch project="p1" q="acct" artifacts={[]} />, { client: c });
  const hit = await screen.findByTestId("search-file-line", {}, { timeout: 2000 });
  expect(hit.textContent).toContain("knowledge.md, line 4");
  expect(hit.querySelector("b")?.textContent).toBe("acct");
  expect(screen.getByTestId("search-file").textContent).toContain("From agents");
  await userEvent.click(hit);
  expect(location.pathname).toBe("/p/p1/file/memory%2Fknowledge.md");
  const { result } = renderHook(() => useOpenedFile("p1", "memory/knowledge.md"));
  expect(result.current?.line).toBe(4);
});

test("a search that failed says why, not that nothing was found", async () => {
  const c = new FakeClient().fail("filesSearch", "unavailable", "Mini is offline", "away");
  renderScreen(<FileSearch project="p1" q="acct" artifacts={[]} />, { client: c });
  const said = await screen.findByTestId("files-search-failed", {}, { timeout: 2000 });
  expect(said.textContent).toBe("Couldn’t search the files: Mini is offline");
  expect(screen.queryByTestId("files-none")).toBeNull();
});
