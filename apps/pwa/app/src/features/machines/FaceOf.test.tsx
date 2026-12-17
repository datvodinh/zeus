import type { Item } from "@app/client";
import { act, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { threadView, threadVm } from "../../test/vm.ts";
import { FaceOf } from "./FaceOf.tsx";

const none = <span data-testid="none">No screen</span>;
const live = (run: string, on = true) => ({ run, live: on, driving: "agent", caption: `Screen of ${run}` });

test("shows the first thread that has a screen: its caption at once, its frame and LIVE once one arrives", () => {
  const c = new FakeClient();
  c.threads.set("t1", threadView());
  c.threads.set("t2", threadView({ screen: live("r2") }));
  c.threads.set("t3", threadView({ screen: live("r3") }));
  renderScreen(
    <FaceOf threads={[threadVm({ id: "t1" }), threadVm({ id: "t2" }), threadVm({ id: "t3" })]} none={none} />,
    { client: c },
  );
  const face = screen.getByTestId("live-screen");
  expect(face.textContent).toBe("Screen of r2");
  expect(face.querySelector("img")).toBeNull();
  expect(c.screens()).toEqual(["r2"]);
  act(() => c.pushFrame({ run: "r2", url: "data:image/jpeg;base64,AAAA", width: 8, height: 8, frame: 1 }));
  expect(face.querySelector("img")?.getAttribute("src")).toBe("data:image/jpeg;base64,AAAA");
  expect(face.textContent).toBe(" LIVEScreen of r2");
});

const ran = (output: string): Item => ({
  type: "tool",
  id: "x1",
  tsMs: 0,
  status: "completed",
  category: "",
  title: "Bash",
  native: "Bash",
  input: '{"command":"dotnet build"}',
  output,
  exitCode: 0,
  content: [],
});

test("fewer than three terminal lines are not a cover yet", () => {
  const c = new FakeClient();
  c.threads.set("t1", threadView({ items: [ran("ok")] }));
  renderScreen(<FaceOf threads={[threadVm({ id: "t1" })]} none={none} />, { client: c });
  expect(screen.getByTestId("none")).toBeTruthy();
});
