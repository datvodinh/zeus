import { act, render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { schedule } from "../test/controlKit.ts";
import { FakeClient } from "../test/fakeClient.ts";
import { file, lists } from "../test/files.ts";
import { wrapper } from "../test/render.tsx";
import { Overview } from "./Overview.tsx";

test("Files and Schedules are whole in their first frame, though they were never open", async () => {
  const client = lists(new FakeClient(), ({ recursive }) => (recursive ? [] : [file("notes.md")])).on(
    "scheduleList",
    () => ({ case: "schedules", value: { schedules: [schedule({ name: "Nightly" })] } }),
  );
  const { Wrap } = wrapper({ client });
  const page = render(<Overview project="p1" tab="threads" />, { wrapper: Wrap });
  await act(async () => {});

  page.rerender(<Overview project="p1" tab="files" />);
  expect(screen.getByTestId("files-root").textContent).toContain("notes.md");
  page.rerender(<Overview project="p1" tab="schedules" />);
  expect(screen.getByTestId("schedule-row").textContent).toContain("Nightly");
});
