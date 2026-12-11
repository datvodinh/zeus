import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../../test/fakeClient.ts";
import { renderScreen } from "../../../test/render.tsx";
import { chatView, stepRow, stepsView, threadView, threadVm } from "../../../test/vm.ts";
import { ThreadScreen } from "../ThreadScreen.tsx";

const click = stepRow({ index: 1, label: "Click (300, 230)", why: "focus the field", atMs: 1_000 });
const tool = stepRow({ index: 2, kind: "tool", label: "Run npm test", hasPicture: false, call: "tc2" });
const failed = stepRow({ index: 3, label: "Type “hi”", status: "failed", hasPicture: false });

function client(): FakeClient {
  const c = new FakeClient();
  const thread = threadVm({ harness: "claude-code" });
  c.threads.set("t1", threadView({ thread }));
  c.chats.set(thread.project, chatView({ threads: [thread] }));
  return c;
}

const show = (c: FakeClient) => renderScreen(<ThreadScreen id="t1" />, { client: c });

test("opening a thread pages its steps from the start", async () => {
  const c = client();
  c.steps.set("t1", stepsView({ loaded: false, more: true }));
  c.on("threadSteps", () => {
    c.steps.set("t1", stepsView({ rows: [click, tool], after: 2 }));
    return { case: "steps", value: { steps: [] } };
  });
  show(c);
  await waitFor(() => expect(screen.getAllByTestId("step-row")).toHaveLength(2));
  expect(c.sentOf("threadSteps")).toEqual([{ thread: "t1", after: 0, limit: 200 }]);
  const rows = screen.getAllByTestId("step-row");
  expect(rows[0]?.textContent).toContain("Click (300, 230)");
  expect(rows[1]?.getAttribute("data-kind")).toBe("tool");
});

test("a thread whose steps are paged asks for nothing, and an empty list stays hidden", () => {
  const c = client();
  show(c);
  expect(c.sentOf("threadSteps")).toEqual([]);
  expect(screen.getByTestId("steps").hidden).toBe(true);
});

test("tapping a computer step shows its picture in the screen's place; Back to Live goes back", async () => {
  const user = userEvent.setup();
  const c = client();
  c.steps.set("t1", stepsView({ rows: [click, tool] }));
  show(c);
  await user.click(screen.getAllByTestId("step-row")[0] as HTMLElement);
  const pic = screen.getByTestId("step-picture");
  expect(within(pic).getByRole("img").getAttribute("src")).toBe("/v1/threads/t1/steps/1");
  expect(pic.textContent).toContain("Click (300, 230)");
  expect(pic.textContent).toContain("focus the field");
  expect(pic.textContent).toContain("Step 1");
  expect(screen.getAllByTestId("step-row")[0]?.getAttribute("aria-pressed")).toBe("true");
  await user.click(screen.getByTestId("back-to-live"));
  expect(screen.queryByTestId("step-picture")).toBeNull();
});

test("a picture that is gone leaves the step's words", async () => {
  const user = userEvent.setup();
  const c = client();
  c.steps.set("t1", stepsView({ rows: [click] }));
  show(c);
  await user.click(screen.getByTestId("step-row"));
  fireEvent.error(within(screen.getByTestId("step-picture")).getByRole("img"));
  expect(within(screen.getByTestId("step-picture")).queryByRole("img")).toBeNull();
  expect(screen.getByTestId("step-picture").textContent).toContain("Click (300, 230)");
});

test("a failed step is marked as failed and keeps no picture", async () => {
  const user = userEvent.setup();
  const c = client();
  c.steps.set("t1", stepsView({ rows: [failed] }));
  show(c);
  const row = screen.getByTestId("step-row");
  expect(row.classList.contains("failed")).toBe(true);
  expect(row.textContent).toContain("Failed");
  await user.click(row);
  expect(within(screen.getByTestId("step-picture")).queryByRole("img")).toBeNull();
});

test("a tool step opens its tool call in the conversation", async () => {
  const user = userEvent.setup();
  const c = client();
  c.threads.set(
    "t1",
    threadView({
      thread: threadVm({ harness: "claude-code" }),
      items: [
        {
          type: "tool",
          id: "tc2",
          tsMs: 1,
          status: "completed",
          category: "execute",
          title: "Run npm test",
          native: "Bash",
          input: '{"command":"npm test"}',
          output: "3 passed",
          exitCode: 0,
          content: [],
        },
      ],
    }),
  );
  c.steps.set("t1", stepsView({ rows: [tool] }));
  show(c);
  Element.prototype.scrollIntoView = () => {};
  await user.click(screen.getByTestId("step-row"));
  expect(screen.queryByTestId("step-picture")).toBeNull();
  expect(screen.getByTestId("tool").getAttribute("aria-expanded")).toBe("true");
});

test("scrolling to the end of a full page asks for the next one", () => {
  const c = client();
  c.steps.set("t1", stepsView({ rows: [click, tool], after: 200, more: true }));
  show(c);
  const box = screen.getByTestId("steps");
  fireEvent.scroll(box);
  expect(c.sentOf("threadSteps")).toEqual([{ thread: "t1", after: 200, limit: 200 }]);
});
