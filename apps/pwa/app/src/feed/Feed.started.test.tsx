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
    // Open, the box is as tall as its words, so it grows to there instead of jumping.
    expect(text.style.maxHeight).toBe("900px");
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

describe("a thread the coordinator started", () => {
  const t = threadVm({ id: "t2", title: "Fix currency", rested: true, updatedMs: 1700000000000 });
  const card = (thread = t) => ({ ...item("thread", { thread }), id: `card:${thread.id}` });

  test("is a pill under the message that started it: its icon, its name and its state in words", async () => {
    show([messageItem({ author: "human", text: "fix it" }), messageItem({ text: "On it." }), card()]);
    const pill = screen.getByTestId("thread-chip");
    expect(pill.classList.contains("tpill")).toBe(true);
    expect(pill.querySelector(".tic")?.getAttribute("data-look")).toBe("done");
    expect(pill.querySelector("b")?.textContent).toBe("Fix currency");
    expect(pill.querySelector(".tpill-state")?.textContent).toMatch(/^Done · \d/);
    await userEvent.click(pill);
    expect(location.pathname).toBe("/t/t2");
  });

  test("a message sent on to a thread is a gray bubble labelled To and the thread, and the label opens it", async () => {
    show([
      item("relay", { thread: "t2", threadTitle: "Fix currency", text: "Use the **EU** rates." }),
      toolItem(),
    ]);
    const sent = screen.getByTestId("relay-sent");
    expect(sent.classList.contains("cbub")).toBe(true);
    expect(within(sent).getByTestId("relay-open").textContent).toBe("\u2197To Fix currency");
    expect(within(sent).getByTestId("relay-body").querySelector("strong")?.textContent).toBe("EU");
    expect(within(sent).queryByTestId("relay-more")).toBeNull();
    await userEvent.click(within(sent).getByTestId("relay-open"));
    expect(location.pathname).toBe("/t/t2");
  });

  test("a long message sent on shows two lines with Show more; one a thread sent the coordinator opens nothing", async () => {
    const tall = vi.spyOn(Element.prototype, "scrollHeight", "get").mockImplementation(function (
      this: Element,
    ) {
      return this.classList.contains("relay-text") ? 400 : 0;
    });
    show([item("relay", { thread: "", threadTitle: "", text: "Rates applied." })], inThread());
    const sent = screen.getByTestId("relay-sent");
    expect(sent.querySelector(".relay-to")?.textContent).toBe("\u2197To the coordinator");
    expect(within(sent).queryByTestId("relay-open")).toBeNull();
    const body = within(sent).getByTestId("relay-body");
    expect(body.style.maxHeight).toBe("48px");
    await userEvent.click(within(sent).getByTestId("relay-more"));
    expect(body.style.maxHeight).toBe("400px");
    expect(within(sent).getByTestId("relay-more").textContent).toBe("Show less");
    tall.mockRestore();
  });
});
