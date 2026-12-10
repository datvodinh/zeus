import { Icon } from "@app/ui";
import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ComponentProps } from "react";
import { describe, expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { toolItem } from "../../test/feedItems.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, questionVm, threadView, threadVm } from "../../test/vm.ts";
import { ThreadFace } from "./ThreadFace.tsx";
import { ThreadMiniCard } from "./ThreadMiniCard.tsx";
import { ThreadsButton } from "./ThreadsButton.tsx";

function iconHtml(name: ComponentProps<typeof Icon>["name"]): string {
  const { container, unmount } = render(<Icon name={name} size="l" />);
  const html = container.innerHTML;
  unmount();
  return html;
}

function face(over: Parameters<typeof threadVm>[0], view = threadView(), live?: boolean) {
  const client = new FakeClient();
  client.threads.set("t1", view);
  renderScreen(<ThreadFace thread={threadVm(over)} live={live} />, { client });
  return { client, html: () => document.body.lastElementChild?.innerHTML ?? "" };
}

const screenOf = (live: boolean) =>
  threadView({ screen: { run: "r1", live, driving: "agent", caption: "" } });
const frame = { run: "r1", url: "blob:frame", width: 10, height: 10, frame: 1 };

describe("ThreadFace", () => {
  test.each([
    [{ state: "paused" }, "pause"],
    [{ state: "needs_you" }, "warn"],
    [{ state: "failed" }, "warn"],
    [{ state: "done" }, "check"],
    [{ state: "review_ready" }, "check"],
  ] as const)("with no screen and no terminal, %o shows the %s icon", (over, icon) => {
    const want = iconHtml(icon);
    expect(face(over).html()).toBe(want);
  });

  test("a working thread shows dots only while its turn runs", () => {
    const idle = face({ state: "working", active: false });
    expect(idle.html()).toBe("");
    face({ state: "working", active: true });
    expect(screen.getByRole("img", { name: "Working" })).toBeTruthy();
  });

  test("keeps the thread's stream while shown", () => {
    expect(face({ state: "working" }).client.watched.has("thread:t1")).toBe(true);
  });

  test("the last terminal output is the face of a thread that is not done", () => {
    const view = threadView({ items: [toolItem({ title: "make", output: "ok" })] });
    face({ state: "working", active: true }, view);
    expect(screen.getByTestId("terminal-face").textContent).toBe("ok");
    expect(screen.getByTestId("face-spin")).toBeTruthy();
  });

  test("a done thread shows its check, not its last terminal", () => {
    face({ state: "done" }, threadView({ items: [toolItem({ title: "make", output: "ok" })] }));
    expect(screen.queryByTestId("terminal-face")).toBeNull();
  });

  test("a live screen is watched, and shown once a frame arrives", () => {
    const { client } = face({ state: "working", active: true }, screenOf(true));
    expect(client.screens()).toEqual(["r1"]);
    expect(document.querySelector("img")).toBeNull();
    act(() => client.pushFrame(frame));
    expect(document.querySelector("img")?.getAttribute("src")).toBe("blob:frame");
  });

  test("a screen that is not live is not watched", () => {
    expect(face({ state: "working" }, screenOf(false)).client.screens()).toEqual([]);
  });

  test("live off does not watch the screen", () => {
    expect(face({ state: "working", active: true }, screenOf(true), false).client.screens()).toEqual([]);
  });

  test("a paused thread shows pause even when it has a screen", () => {
    const want = iconHtml("pause");
    expect(face({ state: "paused" }, screenOf(false)).html()).toBe(want);
  });
});

describe("ThreadMiniCard", () => {
  test("shows the title and the state line, and opens the thread", async () => {
    renderScreen(
      <ThreadMiniCard t={threadVm({ id: "t9", title: "Ship it", state: "done", latest: "Merged" })} />,
    );
    const card = screen.getByTestId("thread-card");
    expect(card.querySelector("b")?.textContent).toBe("Ship it");
    expect(card.querySelector("small")?.textContent).toBe("Merged");
    expect(screen.queryByTestId("open-sign-in")).toBeNull();
    await userEvent.click(card);
    expect(location.pathname).toBe("/t/t9");
  });

  test("a working thread with a plan leads its line with the count in mono and the step", () => {
    renderScreen(
      <ThreadMiniCard
        t={threadVm({
          state: "working",
          latest: "Ran tests",
          planNow: 2,
          planTotal: 5,
          planStep: "Prepare refunds",
        })}
      />,
    );
    const line = screen.getByTestId("thread-card").querySelector("small");
    expect(line?.textContent).toBe("2/5 · Prepare refunds");
    expect(line?.querySelector(".mono")?.textContent).toBe("2/5");
  });

  test.each([
    ["no plan", { state: "working" as const, latest: "Ran tests" }, "Ran tests"],
    [
      "a plan with no step words",
      { state: "working" as const, latest: "Ran tests", planNow: 1, planTotal: 3 },
      "1/3 · Ran tests",
    ],
    [
      "a plan, but not working",
      { state: "done" as const, latest: "Merged", planNow: 3, planTotal: 3 },
      "Merged",
    ],
  ])("%s: the line is %j", (_, over, want) => {
    renderScreen(<ThreadMiniCard t={threadVm(over)} />);
    expect(screen.getByTestId("thread-card").querySelector("small")?.textContent).toBe(want);
  });

  test("a thread waiting for a sign-in carries the way to it under the card", async () => {
    renderScreen(
      <ThreadMiniCard t={threadVm({ state: "needs_you", signIn: "l1", reason: "Sign in to Codex" })} />,
    );
    expect(screen.getByTestId("thread-card").querySelector("small")?.textContent).toBe("Sign in to Codex");
    await userEvent.click(screen.getByTestId("open-sign-in"));
    expect(location.pathname).toBe("/inbox/l1");
  });
});

function showButton(chat = chatView({ project: "p1" }), path = "/p/p1") {
  history.replaceState(null, "", path);
  const client = new FakeClient();
  client.chats.set("p1", chat);
  renderScreen(<ThreadsButton project="p1" />, { client });
  return screen.getByTestId("open-threads");
}

describe("ThreadsButton", () => {
  test("on the chat it is not pressed, and opens the threads pane", async () => {
    const b = showButton();
    expect(b.getAttribute("aria-pressed")).toBe("false");
    expect(b.getAttribute("aria-label")).toBe("Threads");
    expect(screen.queryByTestId("needs-you-dot")).toBeNull();
    await userEvent.click(b);
    expect(location.pathname).toBe("/p/p1/threads");
    expect(b.getAttribute("aria-pressed")).toBe("true");
  });

  test("with the pane open it is pressed, and closes the pane", async () => {
    const b = showButton(undefined, "/p/p1/t/t1");
    expect(b.className).toContain(" on");
    await userEvent.click(b);
    expect(location.pathname).toBe("/p/p1");
  });

  test("a thread that needs you puts the dot on it", () => {
    const b = showButton(
      chatView({ project: "p1", threads: [threadVm(), threadVm({ id: "t2", state: "needs_you" })] }),
    );
    expect(b.getAttribute("aria-label")).toBe("Threads, one asks");
    expect(screen.getByTestId("needs-you-dot")).toBeTruthy();
  });

  test.each([
    ["open", true],
    ["answered", false],
  ])("a question that is %s puts the dot on it: %s", (state, dot) => {
    showButton(
      chatView({
        project: "p1",
        items: [{ type: "question", id: "q1", tsMs: 0, question: questionVm({ state }) }],
      }),
    );
    expect(screen.queryByTestId("needs-you-dot") !== null).toBe(dot);
  });
});
