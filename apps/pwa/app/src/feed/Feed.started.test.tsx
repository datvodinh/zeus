import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test, vi } from "vitest";
import { inThread, showFeed as show } from "../test/feed.tsx";
import { agentItem, item, startedItem } from "../test/feedItems.ts";

afterEach(() => vi.restoreAllMocks());

const tall = (id: string, high: number) =>
  vi.spyOn(Element.prototype, "scrollHeight", "get").mockImplementation(function (this: Element) {
    return this.getAttribute("data-testid") === id ? high : 0;
  });

describe("how a thread started", () => {
  const file = { path: "uploads/spec.pdf", size: 12, mime: "application/pdf" };
  const yours = (id: string, text: string, files = [] as (typeof file)[]) => ({
    id,
    tsMs: 1,
    authorName: "Ada",
    text,
    files,
  });

  test("it opens on your messages with their files, then the coordinator's brief", () => {
    const from = [yours("m1", "Fix the **export** button", [file]), yours("m2", "On Safari")];
    show(
      [startedItem({ from, brief: "Find why export does *nothing* on Safari." }), agentItem("Looking")],
      inThread(),
    );
    const start = within(screen.getByTestId("thread-start"));
    expect(start.getAllByTestId("you-message").map((e) => e.textContent)).toEqual([
      "Fix the export button",
      "On Safari",
    ]);
    expect(start.getByTestId("sent-file").textContent).toContain("spec.pdf");
    expect(start.getByTestId("thread-brief").querySelector("em")?.textContent).toBe("nothing");
    const order = [...document.querySelectorAll("[data-testid=thread-start], [data-testid=agent-text]")];
    expect(order.map((e) => e.getAttribute("data-testid"))).toEqual(["thread-start", "agent-text"]);
  });

  test("a brief you wrote yourself stands on your side", () => {
    show([startedItem({ by: "you", brief: "Fix it" })], inThread());
    expect(screen.getByTestId("thread-brief").className).toContain("mine");
  });

  test("a long brief shows six lines until you ask for the rest", async () => {
    tall("brief-text", 900);
    show([startedItem({ brief: "Find why export does nothing on Safari." })], inThread());
    const text = screen.getByTestId("brief-text");
    const more = screen.getByTestId("brief-more");
    expect([text.style.maxHeight, more.textContent, more.getAttribute("aria-expanded")]).toEqual([
      "144px",
      "More",
      "false",
    ]);
    await userEvent.click(more);
    expect([text.style.maxHeight, more.textContent, more.getAttribute("aria-expanded")]).toEqual([
      "900px",
      "Less",
      "true",
    ]);
  });

  test("a brief a little over six lines is whole: a fold would save nothing", () => {
    tall("brief-text", 150);
    show([startedItem({ brief: "Fix it" })], inThread());
    expect(screen.getByTestId("brief-text").style.maxHeight).toBe("");
    expect(screen.queryByTestId("brief-more")).toBeNull();
  });
});

describe("a message sent on", () => {
  test("says who was told, opens to the words, and goes to the thread", async () => {
    show([item("relay", { thread: "t2", threadTitle: "Fix currency", text: "Use the **EU** rates." })]);
    const line = screen.getByTestId("relay-sent");
    expect(line.textContent).toBe("Told Fix currency");
    await userEvent.click(line);
    expect(line.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByTestId("relay-body").querySelector("strong")?.textContent).toBe("EU");
    await userEvent.click(screen.getByTestId("relay-open"));
    expect(location.pathname).toBe("/t/t2");
  });

  test("one to the coordinator opens no thread", async () => {
    show([item("relay", { thread: "", threadTitle: "", text: "Rates applied." })], inThread());
    expect(screen.getByTestId("relay-sent").textContent).toBe("Told the coordinator");
    await userEvent.click(screen.getByTestId("relay-sent"));
    expect(screen.queryByTestId("relay-open")).toBeNull();
  });
});
