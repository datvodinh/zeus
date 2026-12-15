import type { Item } from "@app/client";
import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, questionVm, threadVm } from "../../test/vm.ts";
import { StatusLine } from "./StatusLine.tsx";

const line = () => screen.getByTestId("chat-status").textContent;
const question = (id: string, state: string): Item => ({
  type: "question",
  id,
  tsMs: 0,
  question: questionVm({ id, state }),
});

test("says All quiet when nothing works and nothing needs you", () => {
  renderScreen(<StatusLine chat={chatView()} />);
  expect(line()).toBe("All quiet");
});

test("counts the working threads and the ones that need you, with a separator between", () => {
  const chat = chatView({
    threads: [
      threadVm({ id: "a", state: "working" }),
      threadVm({ id: "b", state: "working" }),
      threadVm({ id: "c", state: "needs_you" }),
      threadVm({ id: "d", state: "done" }),
    ],
  });
  renderScreen(<StatusLine chat={chat} />);
  expect(screen.getByTestId("status-working").textContent).toBe("2 working");
  expect(screen.getByTestId("status-needs").textContent).toBe("1 needs you");
  expect(line()).toBe("2 working·1 needs you");
});

test("a thread whose turn has ended is at rest, not working", () => {
  const chat = chatView({
    threads: [threadVm({ id: "a", state: "working", rested: true }), threadVm({ id: "b", state: "working" })],
  });
  renderScreen(<StatusLine chat={chat} />);
  expect(line()).toBe("1 working");
});

test("needs you is the larger of open questions and threads that need you", () => {
  const chat = chatView({
    threads: [threadVm({ id: "c", state: "needs_you" })],
    items: [question("q1", "open"), question("q2", "open"), question("q3", "answered")],
  });
  renderScreen(<StatusLine chat={chat} />);
  expect(line()).toBe("2 needs you");
});

test("offline replaces the working count and keeps what needs you", () => {
  const client = new FakeClient();
  client.connection = "offline";
  const chat = chatView({
    threads: [threadVm({ id: "a", state: "working" }), threadVm({ id: "c", state: "needs_you" })],
  });
  renderScreen(<StatusLine chat={chat} />, { client });
  expect(line()).toBe("Offline·1 needs you");
  expect(screen.queryByTestId("status-working")).toBeNull();
});

test("a restore is named before an away computer", () => {
  renderScreen(<StatusLine chat={chatView()} away="Studio" restoring="Laptop" />);
  expect(screen.getByTestId("coordinator-restoring").textContent).toBe("Restoring on Laptop");
  expect(screen.queryByTestId("coordinator-away")).toBeNull();
});

test("an away computer is named and hides the working count", () => {
  const chat = chatView({ threads: [threadVm({ state: "working" })] });
  renderScreen(<StatusLine chat={chat} away="Studio" />);
  expect(line()).toBe("Studio is offline");
});

test("the standby line shows only while everything is quiet", () => {
  renderScreen(<StatusLine chat={chatView()} standby="On Laptop until Studio is back" />);
  expect(screen.getByTestId("coordinator-standby-line").textContent).toBe("On Laptop until Studio is back");
});

test("the standby line gives way to working threads", () => {
  const chat = chatView({ threads: [threadVm({ state: "working" })] });
  renderScreen(<StatusLine chat={chat} standby="On Laptop until Studio is back" />);
  expect(line()).toBe("1 working");
});

test("a move names the computer it goes to and keeps the counts beside it", () => {
  const chat = chatView({
    threads: [threadVm({ id: "a", state: "working" }), threadVm({ id: "c", state: "needs_you" })],
  });
  renderScreen(<StatusLine chat={chat} moving="mac-studio" />);
  expect(screen.getByTestId("coordinator-moving").textContent).toBe("Moving to mac-studio");
  expect(line()).toBe("Moving to mac-studio·1 working·1 needs you");
});

test("a quiet move says only where it goes", () => {
  renderScreen(<StatusLine chat={chatView()} moving="mac-studio" />);
  expect(line()).toBe("Moving to mac-studio");
});

test("a project lost with its removed computer says only that", () => {
  const chat = chatView({ threads: [threadVm({ id: "c", state: "needs_you" })] });
  renderScreen(<StatusLine chat={chat} lost away="linux-02" />);
  expect(line()).toBe("Its computer was removed");
});
