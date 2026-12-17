import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ComponentProps } from "react";
import { describe, expect, test, vi } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { agentItem, item, messageItem, startedItem, toolItem } from "../test/feedItems.ts";
import { wrapper } from "../test/render.tsx";
import { threadVm } from "../test/vm.ts";
import { Feed } from "./Feed.tsx";

type Props = ComponentProps<typeof Feed>;

function show(items: Props["items"], over: Partial<Props> = {}) {
  const { Wrap } = wrapper({ client: new FakeClient() });
  render(<Feed items={items} stream="chat:p1" project="p1" {...over} />, { wrapper: Wrap });
}
const inThread = (over: Partial<Props> = {}): Partial<Props> => ({ stream: "thread:t1", ...over });

describe("how a thread started", () => {
  const file = { path: "uploads/spec.pdf", size: 12, mime: "application/pdf" };

  test("a thread opens on your message with its files, then the coordinator's brief", () => {
    show(
      [
        startedItem({
          tsMs: Date.now(),
          from: [{ id: "m1", tsMs: 1, authorName: "Ada", text: "Fix the **export** button", files: [file] }],
          brief: "Find why export does *nothing* on Safari.",
        }),
        agentItem("Looking"),
      ],
      inThread(),
    );
    const start = screen.getByTestId("thread-start");
    expect(screen.getByTestId("thread-start-line").textContent).toMatch(
      /^Started from the project chat · \d/,
    );
    expect(within(start).getByTestId("you-message").textContent).toBe("Fix the **export** button");
    expect(within(start).getByTestId("sent-file").textContent).toContain("spec.pdf");
    const brief = within(start).getByTestId("thread-brief");
    expect(brief.querySelector(".cbub-label")?.textContent).toBe("Coordinator's brief");
    expect(brief.querySelector("em")?.textContent).toBe("nothing");
    const order = [...document.querySelectorAll("[data-testid=thread-start], [data-testid=agent-text]")];
    expect(order.map((e) => e.getAttribute("data-testid"))).toEqual(["thread-start", "agent-text"]);
  });

  test("several of your messages are all there, in order", () => {
    show(
      [
        startedItem({
          from: [
            { id: "m1", tsMs: 1, authorName: "Ada", text: "The export button does nothing", files: [] },
            { id: "m2", tsMs: 2, authorName: "Ada", text: "On Safari", files: [] },
          ],
          brief: "Fix it",
        }),
      ],
      inThread(),
    );
    expect(screen.getAllByTestId("you-message").map((e) => e.textContent)).toEqual([
      "The export button does nothing",
      "On Safari",
    ]);
  });

  test("a thread you started shows only your words", () => {
    show(
      [
        startedItem({
          by: "you",
          title: "Started by you",
          from: [{ id: "", tsMs: 1, authorName: "", text: "Tidy the docs", files: [] }],
          briefLabel: "",
        }),
      ],
      inThread(),
    );
    expect(screen.getByTestId("thread-start-line").textContent).toContain("Started by you");
    expect(screen.getByTestId("you-message").textContent).toBe("Tidy the docs");
    expect(screen.queryByTestId("thread-brief")).toBeNull();
  });

  test("a scheduled thread's line is the schedule's own, and its brief is the schedule's task", () => {
    show(
      [
        startedItem({
          by: "schedule",
          title: "Scheduled · daily 8 AM",
          tsMs: Date.now(),
          briefLabel: "The schedule's task",
          brief: "Check the backups",
        }),
      ],
      inThread(),
    );
    expect(screen.getByTestId("thread-start-line").textContent).toBe("Scheduled · daily 8 AM");
    expect(screen.getByTestId("thread-brief").textContent).toBe("The schedule's taskCheck the backups");
  });

  test("a long brief shows six lines with Show more, and Show less folds it again", async () => {
    const tall = vi.spyOn(Element.prototype, "scrollHeight", "get").mockImplementation(function (
      this: Element,
    ) {
      return this.classList.contains("brief-text") ? 900 : 0;
    });
    show(
      [startedItem({ brief: "Find why export does nothing on Safari, then every other browser." })],
      inThread(),
    );
    const text = screen.getByTestId("brief-text");
    expect(text.classList.contains("cut")).toBe(true);
    expect(text.style.maxHeight).toBe("144px");
    expect(screen.getByTestId("brief-more").textContent).toBe("Show more");
    expect(screen.getByTestId("brief-more").getAttribute("aria-expanded")).toBe("false");

    await userEvent.click(screen.getByTestId("brief-more"));
    expect(text.classList.contains("cut")).toBe(false);
    expect(text.style.maxHeight).toBe("");
    expect(screen.getByTestId("brief-more").textContent).toBe("Show less");

    await userEvent.click(screen.getByTestId("brief-more"));
    expect(text.classList.contains("cut")).toBe(true);
    tall.mockRestore();
  });

  test("a brief that fits is whole and has no Show more", () => {
    const short = vi.spyOn(Element.prototype, "scrollHeight", "get").mockImplementation(function (
      this: Element,
    ) {
      return this.classList.contains("brief-text") ? 150 : 0;
    });
    show([startedItem({ brief: "Fix it" })], inThread());
    expect(screen.getByTestId("brief-text").classList.contains("cut")).toBe(false);
    expect(screen.queryByTestId("brief-more")).toBeNull();
    short.mockRestore();
  });

  test("the chat never draws a start", () => {
    show([startedItem({ brief: "Fix it" })]);
    expect(screen.queryByTestId("thread-start")).toBeNull();
  });
});

describe("a thread's line under the coordinator's bubble", () => {
  const t = threadVm({ id: "t2", title: "Fix currency", rested: true, updatedMs: 1700000000000 });
  const card = (thread = t) => ({ ...item("thread", { thread }), id: `card:${thread.id}` });

  test("right under the message that started it, the line hangs from the bubble", () => {
    show([messageItem({ author: "human", text: "fix it" }), messageItem({ text: "On it." }), card()]);
    expect(screen.getByTestId("thread-chip").classList.contains("hung")).toBe(true);
  });

  test("calls and thoughts the chat does not draw do not come between them", () => {
    show([messageItem({ text: "On it." }), item("thought", { text: "hm" }), toolItem(), card()]);
    expect(screen.getByTestId("thread-chip").classList.contains("hung")).toBe(true);
  });

  test("a second thread started by the same message hangs under the first line", () => {
    const u = threadVm({ id: "t3", title: "Fix taxes" });
    show([messageItem({ text: "Two threads." }), card(), card(u)]);
    expect(screen.getAllByTestId("thread-chip").map((e) => e.classList.contains("hung"))).toEqual([
      true,
      true,
    ]);
  });

  test("under your own message or a thread's post it stands alone", () => {
    show([messageItem({ author: "human", text: "fix it" }), card()]);
    expect(screen.getByTestId("thread-chip").classList.contains("hung")).toBe(false);
  });
});
