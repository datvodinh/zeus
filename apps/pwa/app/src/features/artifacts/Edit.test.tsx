import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { resetPages } from "../../components/artifacts/load.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { bodyVm } from "../../test/kindsKit.ts";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm, chatView, threadVm } from "../../test/vm.ts";
import { ArtifactScreen } from "./ArtifactScreen.tsx";

const v1 = "# Notes\n\nShip on Friday.";
const v2 = "# Notes\n\nShip on Tuesday.";

beforeEach(() => {
  resetPages();
  vi.stubGlobal(
    "fetch",
    vi.fn((url: string) => Promise.resolve(new Response(url.includes("version=2") ? v2 : v1))),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
});

function show(wide: boolean, kind = "doc") {
  const c = new FakeClient();
  for (const t of [v1, v2])
    c.bodies.set(t, bodyVm({ sections: [{ anchor: "section:notes", label: "Notes", markdown: t }] }));
  const at = (version: number) =>
    chatView({
      artifacts: [artifactVm({ name: "notes", kind, version })],
      threads: [threadVm({ id: "th1" })],
    });
  c.chats.set("p1", at(1));
  renderScreen(<ArtifactScreen project="p1" name="notes" />, { client: c, wide });
  return { c, at };
}

async function edit(text: string) {
  await userEvent.click(screen.getByTestId("artifact-more"));
  await userEvent.click(screen.getByTestId("artifact-edit-open"));
  const box = await screen.findByTestId<HTMLTextAreaElement>("artifact-edit-text");
  await waitFor(() => expect(box.value).toBe(v1));
  expect(screen.getByTestId<HTMLButtonElement>("artifact-edit-save").disabled).toBe(true);
  await userEvent.clear(box);
  await userEvent.type(box, text);
  await userEvent.click(screen.getByTestId("artifact-edit-save"));
  return box;
}

test("on a phone, Edit opens the live version's file and Save as v2 makes the version the viewer moves to", async () => {
  const { c, at } = show(false);
  c.on("artifactEdit", () => {
    c.chats.set("p1", at(2));
    c.emit("chat:p1");
    return { case: "artifactEdited", value: { artifact: {} } };
  });
  await edit("Ship on Tuesday.");
  expect(c.sentOf("artifactEdit")).toEqual([
    { project: "p1", name: "notes", base: 1, text: "Ship on Tuesday." },
  ]);
  await waitFor(() => expect(screen.getByTestId("artifact-version").textContent).toBe("v2"));
  expect(screen.queryByTestId("artifact-edit")).toBeNull();
  expect(screen.queryByTestId("artifact-updated")).toBeNull();
});

test("wide, an edit made while a newer version came in is refused, says so, and keeps your text", async () => {
  const { c } = show(true);
  c.fail(
    "artifactEdit",
    "stale_base",
    "v2 of notes came in while you edited v1: open it and make your edit on it",
  );
  const box = await edit("Ship on Tuesday.");
  expect((await screen.findByTestId("artifact-edit-error")).textContent).toContain("v2 of notes came in");
  expect(box.value).toBe("Ship on Tuesday.");
});

test("media has no Edit", async () => {
  show(false, "media");
  await userEvent.click(screen.getByTestId("artifact-more"));
  expect(screen.getByTestId("artifact-versions-open")).toBeTruthy();
  expect(screen.queryByTestId("artifact-edit-open")).toBeNull();
});
