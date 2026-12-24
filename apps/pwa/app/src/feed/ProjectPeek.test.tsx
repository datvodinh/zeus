import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { item, messageItem, toolItem } from "../test/feedItems.ts";
import { project, renderScreen } from "../test/render.tsx";
import { chatView, questionVm } from "../test/vm.ts";
import { ProjectPeek } from "./ProjectPeek.tsx";

test("a held project shows the end of its chat: what was said and what it asks, not what it did", () => {
  const client = new FakeClient();
  client.chats.set(
    "p1",
    chatView({
      items: [
        ...Array.from({ length: 6 }, (_, i) => messageItem({ author: "human", text: `Old ${i}` })),
        toolItem({ title: "Read a.ts" }),
        messageItem({ text: "It **works**" }),
        item("question", { question: questionVm() }),
      ],
    }),
  );
  renderScreen(<ProjectPeek p={project()}>Site</ProjectPeek>, { client });
  const said = [...screen.getByTestId("project-peek").querySelectorAll(".feed > div")];
  expect(said.map((d) => d.textContent)).toEqual([
    "Old 2",
    "Old 3",
    "Old 4",
    "Old 5",
    "It works",
    "Which database?",
  ]);
  expect(said[4]?.querySelector("strong")).toBeTruthy();
});

test("a project with an empty chat shows only its row", () => {
  renderScreen(<ProjectPeek p={project()}>Site</ProjectPeek>);
  expect(screen.getByTestId("project-peek").textContent).toBe("Site");
});
