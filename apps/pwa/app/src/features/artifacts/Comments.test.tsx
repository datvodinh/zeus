import type { ArtifactBodyVm, ArtifactCommentVm, ArtifactVm, ThreadVm } from "@app/client";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { resetPages } from "../../components/artifacts/load.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import {
  bodyVm,
  chartVm,
  commentsVm,
  commentVm,
  diagramVm,
  mediaVm,
  slideVm,
  tableVm,
} from "../../test/kindsKit.ts";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm, chatView, threadVm } from "../../test/vm.ts";
import { ArtifactScreen } from "./ArtifactScreen.tsx";

const entry = "the entry's text";
const deck = bodyVm({
  kind: "deck",
  slides: [
    slideVm({ id: "cover", title: "Q4 plan", label: "Slide 1 · Q4 plan" }),
    slideVm({ id: "rev", title: "Revenue", label: "Slide 2 · Revenue" }),
  ],
});

beforeEach(() => {
  resetPages();
  vi.stubGlobal(
    "fetch",
    vi.fn((url: string) =>
      Promise.resolve(
        url.includes("/open")
          ? Response.json({ url: "https://content.example/c/tok/", expires_ms: Date.now() + 3_600_000 })
          : new Response(entry),
      ),
    ),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
});

interface Shown {
  wide?: boolean;
  art?: Partial<ArtifactVm>;
  body?: ArtifactBodyVm;
  thread?: Partial<ThreadVm>;
  comments?: ArtifactCommentVm[];
}

function chat(art: Partial<ArtifactVm>, thread: Partial<ThreadVm>) {
  return chatView({
    artifacts: [artifactVm({ name: "deck", kind: "deck", entry: "deck.json", ...art })],
    threads: [threadVm({ id: "th1", title: "Plan the quarter", ...thread })],
  });
}

function show({ wide = false, art = {}, body = deck, thread = {}, comments = [] }: Shown = {}) {
  const c = new FakeClient();
  c.bodies.set(entry, body);
  c.comments.set(`p1/${art.name ?? "deck"}`, commentsVm(comments));
  c.chats.set("p1", chat(art, thread));
  c.on("artifactCommentPost", () => ({ case: "artifactComment", value: { comment: { id: "cm9" } } }));
  renderScreen(<ArtifactScreen project="p1" name={art.name ?? "deck"} />, { client: c, wide });
  return c;
}

const revenue = { anchor: "slide:rev", label: "Slide 2 · Revenue" };

test("a deck is drawn slide by slide, each with its number and title under it", async () => {
  show();
  await screen.findByTestId("artifact-deck");
  expect(screen.getAllByTestId("slide")).toHaveLength(2);
  expect([...document.querySelectorAll(".kline1")].map((l) => l.textContent)).toEqual([
    "1 · Q4 plan",
    "2 · Revenue",
  ]);
});

test("on a phone, Comment asks for a slide, and Send to the agent posts the comment on the one picked", async () => {
  const c = show();
  await screen.findByTestId("artifact-deck");
  await userEvent.click(screen.getByTestId("artifact-comment"));
  expect(screen.getByTestId("artifact-picking").textContent).toBe("Tap a slide to commentCancel");
  expect(screen.queryByTestId("artifact-bar")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Comment on Slide 2 · Revenue" }));
  const composer = screen.getByTestId("comment-composer");
  expect(within(composer).getByTestId("comment-anchor").textContent).toBe("Slide 2 · Revenue");
  expect(
    within(composer)
      .getAllByRole("button")
      .map((b) => b.textContent),
  ).toEqual(["Send to the agent", "Just comment"]);
  expect(composer.textContent).toContain("Plan the quarter wakes up, answers here and publishes the change.");
  await userEvent.type(within(composer).getByTestId("comment-text"), "Use Q3 as the baseline");
  await userEvent.click(within(composer).getByTestId("comment-send-agent"));
  expect(c.sentOf("artifactCommentPost")).toEqual([
    { project: "p1", name: "deck", version: 1, ...revenue, text: "Use Q3 as the baseline", toAgent: true },
  ]);
  await waitFor(() => expect(screen.queryByTestId("comment-composer")).toBeNull());
  expect(screen.getByTestId("artifact-bar")).toBeTruthy();
});

test("wide, Just comment keeps it a note, and the slide's thread opens under it", async () => {
  const c = show({ wide: true });
  await screen.findByTestId("artifact-deck");
  await userEvent.click(screen.getByTestId("artifact-comment"));
  expect(screen.getByTestId("artifact-comment").getAttribute("aria-pressed")).toBe("true");
  expect(screen.getByTestId("artifact-picking").textContent).toBe("Click a slide to commentCancel");
  await userEvent.click(screen.getByRole("button", { name: "Comment on Slide 1 · Q4 plan" }));
  const inline = screen.getByTestId("artifact-inline");
  expect(
    within(inline)
      .getAllByRole("button")
      .map((b) => b.textContent),
  ).toEqual(["Just comment", "Send to the agent"]);
  await userEvent.type(within(inline).getByTestId("comment-text"), "A shorter title");
  await userEvent.click(within(inline).getByTestId("comment-send-note"));
  expect(c.sentOf("artifactCommentPost")[0]).toMatchObject({ anchor: "slide:cover", toAgent: false });
  c.comments.set(
    "p1/deck",
    commentsVm([commentVm({ toAgent: false, text: "A shorter title", authorName: "" })]),
  );
  act(() => c.emit("chat:p1"));
  const one = await within(screen.getByTestId("artifact-inline")).findByTestId("comment");
  expect(one.textContent).toMatch(/^You.*A shorter titleComment only$/);
});

test("a failed comment says why and keeps the words", async () => {
  const c = show({ wide: true });
  c.fail("artifactCommentPost", "unavailable", "The project’s computer is offline.");
  await screen.findByTestId("artifact-deck");
  await userEvent.click(screen.getByTestId("artifact-comment"));
  await userEvent.click(screen.getByRole("button", { name: "Comment on Slide 2 · Revenue" }));
  await userEvent.type(screen.getByTestId("comment-text"), "Use Q3");
  await userEvent.click(screen.getByTestId("comment-send-agent"));
  expect((await screen.findByTestId("comment-error")).textContent).toBe("The project’s computer is offline.");
  expect(screen.getByTestId<HTMLTextAreaElement>("comment-text").value).toBe("Use Q3");
});

test("wide, Escape leaves comment mode, and closes the composer", async () => {
  show({ wide: true });
  await screen.findByTestId("artifact-deck");
  await userEvent.click(screen.getByTestId("artifact-comment"));
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByTestId("artifact-picking")).toBeNull();
  await userEvent.click(screen.getByTestId("artifact-comment"));
  await userEvent.click(screen.getByRole("button", { name: "Comment on Slide 2 · Revenue" }));
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByTestId("comment-composer")).toBeNull();
  expect(screen.getByTestId("artifact-viewer").className).toBe("aview");
});

test("a pin counts a part's comments, turns to a check once each sent one is answered, and opens its thread", async () => {
  show({
    comments: [
      commentVm({ id: "a", toAgent: false, text: "Love the cover" }),
      commentVm({ id: "b", toAgent: false, text: "Agreed" }),
      commentVm({
        id: "c",
        ...revenue,
        text: "Use Q3 as the baseline",
        answered: true,
        answers: [
          { id: "r1", text: "Q3 is the baseline now.", authorName: "", version: 1, createdMs: 5_000 },
        ],
      }),
    ],
  });
  await screen.findByTestId("artifact-deck");
  const pins = screen.getAllByTestId("comment-pin");
  expect(pins.map((p) => p.getAttribute("aria-label"))).toEqual(["2 comments", "1 comment, answered"]);
  expect(within(screen.getByTestId("artifact-bar")).getByText("3")).toBeTruthy();
  await userEvent.click(pins[1] as HTMLElement);
  const sheet = screen.getByRole("dialog", { name: "Slide 2 · Revenue" });
  expect(within(sheet).getByTestId("comment").textContent).toContain("Sent to the agent");
  expect(within(sheet).getByTestId("comment-answer").textContent).toMatch(
    /^Plan the quarter.*Q3 is the baseline now\.$/,
  );
  expect(within(sheet).queryByText(/Addressed in/)).toBeNull();
});

test("an answer that came with a newer version says so, and Show brings that version", async () => {
  const answered = commentVm({
    ...revenue,
    answered: true,
    answeredIn: 2,
    answers: [{ id: "r1", text: "Moved the baseline.", authorName: "", version: 2, createdMs: 5_000 }],
  });
  const c = show({ comments: [answered] });
  await screen.findByTestId("artifact-deck");
  c.chats.set("p1", chat({ version: 2 }, {}));
  act(() => c.emit("chat:p1"));
  await screen.findByTestId("artifact-updated");
  await userEvent.click(screen.getByTestId("comment-pin"));
  expect(screen.getByText("Addressed in v2")).toBeTruthy();
  await userEvent.click(screen.getByTestId("comment-show-live"));
  expect(screen.getByTestId("artifact-version").textContent).toBe("v2");
  expect(screen.queryByRole("dialog", { name: "Slide 2 · Revenue" })).toBeNull();
});

test("while the thread works on a comment sent to it, its pin pulses and the thread says it is on it", async () => {
  show({ thread: { active: true }, comments: [commentVm({ ...revenue })] });
  await screen.findByTestId("artifact-deck");
  const pin = screen.getByTestId("comment-pin");
  expect(pin.className).toBe("kpin busy");
  await userEvent.click(pin);
  expect(screen.getByText("Plan the quarter is on it")).toBeTruthy();
});

test("comments on the whole deck pin above its slides", async () => {
  show({ comments: [commentVm({ anchor: "", label: "Q4 plan", text: "Strong overall" })] });
  const whole = await screen.findByText("On the whole deck");
  expect(whole.parentElement?.querySelector("[data-testid=comment-pin]")?.textContent).toBe("1");
});

test.each([
  ["table", bodyVm({ kind: "table", table: tableVm(2) }), "a row", "North"],
  ["diagram", bodyVm({ kind: "diagram", diagram: diagramVm() }), "a box", "Refund asked"],
  ["chart", bodyVm({ kind: "chart", chart: chartVm() }), "the chart", "Sales"],
  ["media", bodyVm({ kind: "media", items: [mediaVm()] }), "an item", "Hero shot"],
  [
    "doc",
    bodyVm({ sections: [{ anchor: "section:goals", label: "Goals", markdown: "## Goals\n\nShip it." }] }),
    "a section",
    "Goals",
  ],
  ["html", bodyVm(), "the page", "Sales"],
])("a %s asks for %s and takes a comment on it", async (kind, body, part, label) => {
  show({ art: { name: "sales", kind, title: "Sales", entry: "media.json" }, body });
  await screen.findByTestId(kind === "html" ? "artifact-frame" : `artifact-${kind}`);
  await userEvent.click(screen.getByTestId("artifact-comment"));
  expect(screen.getByTestId("artifact-picking").textContent).toBe(`Tap ${part} to commentCancel`);
  await userEvent.click(screen.getByRole("button", { name: `Comment on ${label}` }));
  expect(screen.getByTestId("comment-anchor").textContent).toBe(label);
});
