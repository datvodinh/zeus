import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm, chatView } from "../../test/vm.ts";
import { ArtifactsScreen } from "./ArtifactsScreen.tsx";

function show(chat: Parameters<typeof chatView>[0]) {
  const c = new FakeClient();
  c.chats.set("p1", chatView(chat));
  return renderScreen(<ArtifactsScreen project="p1" />, { client: c });
}

test("See all is every artifact as a grid of previews, in the order the core gives, newest first", () => {
  show({
    artifacts: [
      artifactVm({ name: "board", kind: "html", title: "Release board", version: 4, entry: "index.html" }),
      artifactVm({ name: "q4-plan", title: "Q4 plan", version: 2 }),
    ],
  });
  expect(screen.getByTestId("title").textContent).toBe("Artifacts");
  const cards = screen.getAllByTestId("artifact-preview");
  expect(cards.map((c) => c.querySelector("b")?.textContent)).toEqual(["Release board", "Q4 plan"]);
  expect(cards[0]?.querySelector("small")?.textContent).toMatch(/^Page · v4 · /);
  expect(cards[1]?.querySelector("small")?.textContent).toMatch(/^Doc · v2 · /);
});

test("a card opens its artifact, and Back goes to the Overview's Threads", async () => {
  show({ artifacts: [artifactVm()] });
  await userEvent.click(screen.getByRole("button", { name: "Open Q4 plan, updated" }));
  expect(location.pathname).toBe("/p/p1/artifacts/q4-plan");
  await userEvent.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/p/p1/threads");
});

test("a project with none says so once its chat has loaded, and nothing before", () => {
  show({ loaded: false });
  expect(screen.queryByTestId("artifacts-empty")).toBeNull();
  show({});
  expect(screen.getByTestId("artifacts-empty").textContent).toContain("No artifacts yet");
});
