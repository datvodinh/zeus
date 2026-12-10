import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { VersionsSheet } from "./VersionsSheet.tsx";

test("lists the versions newest first with who, when and size; the current one says so; a tap opens it", async () => {
  const c = new FakeClient().on("fileVersions", () => ({
    case: "fileVersions",
    value: {
      versions: [
        { version: 2, by: { kind: "thread", threadTitle: "Fix totals" }, atMs: 0n, size: 2048n },
        { version: 1, by: { kind: "human" }, atMs: 0n, size: 12n },
      ],
    },
  }));
  const onOpen = vi.fn();
  renderScreen(<VersionsSheet project="p1" path="a.md" current={2} onOpen={onOpen} onClose={() => {}} />, {
    client: c,
  });
  const rows = await screen.findAllByTestId("file-version");
  expect(rows.map((r) => r.textContent)).toEqual(["v2CurrentFix totals · 2 KB", "v1You · 12 B"]);
  await userEvent.click(rows[1] as HTMLElement);
  expect(onOpen).toHaveBeenCalledWith(1);
  expect(c.sentOf("fileVersions")).toEqual([{ project: "p1", path: "a.md" }]);
});

test("a file with no earlier version says so", async () => {
  const c = new FakeClient().on("fileVersions", () => ({ case: "fileVersions", value: { versions: [] } }));
  renderScreen(<VersionsSheet project="p1" path="a.md" current={1} onOpen={() => {}} onClose={() => {}} />, {
    client: c,
  });
  expect(await screen.findByText("Only this version")).toBeTruthy();
});
