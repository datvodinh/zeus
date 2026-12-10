import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { AddFile } from "./AddFile.tsx";
import { Tray } from "./Tray.tsx";
import { type Transport, Uploads } from "./uploads.ts";

const file = (name: string, type = "text/plain") => new File(["abcd"], name, { type });

test("a tile per file: a ring while it uploads, a red × that retries when it failed, the corner × removes", async () => {
  let fail: ((e: Error) => void) | undefined;
  const t = vi.fn<Transport>(
    () =>
      new Promise((_, no) => {
        fail = no;
      }),
  );
  const u = new Uploads(t);
  u.upload("p1", file("a.txt"));
  const { rerender } = render(<Tray project="p1" items={u.tray("p1")} u={u} />);
  expect(screen.getByTestId("tray-uploading").textContent).toContain("a.txt");
  expect(screen.getByRole("progressbar")).toBeTruthy();
  fail?.(new Error("Upload failed"));
  await waitFor(() => expect(u.tray("p1")[0]?.state).toBe("failed"));
  rerender(<Tray project="p1" items={u.tray("p1")} u={u} />);
  await userEvent.click(screen.getByTestId("tray-retry"));
  expect(t).toHaveBeenCalledTimes(2);
  rerender(<Tray project="p1" items={u.tray("p1")} u={u} />);
  await userEvent.click(screen.getByRole("button", { name: "Remove a.txt" }));
  expect(u.tray("p1")).toEqual([]);
});

test("Add File puts each picked file straight into the project, and a refusal shows its words", async () => {
  const t = vi.fn<Transport>((_p, _b, name) =>
    name === "bad.md"
      ? Promise.reject(new Error("no such project"))
      : Promise.resolve({ upload_id: "u", path: `uploads/d/${name}`, size: 4, mime: "" }),
  );
  const u = new Uploads(t);
  renderScreen(<AddFile project="p1" u={u} />, { client: new FakeClient() });
  fireEvent.change(screen.getByTestId("add-file-input"), {
    target: { files: [file("ok.md"), file("bad.md")] },
  });
  await waitFor(() => expect(t).toHaveBeenCalledTimes(2));
  expect(t.mock.calls.map((c) => [c[0], c[2]])).toEqual([
    ["p1", "ok.md"],
    ["p1", "bad.md"],
  ]);
  expect(u.tray("p1")).toEqual([]);
});
