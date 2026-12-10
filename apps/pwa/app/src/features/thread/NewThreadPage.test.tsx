import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { NewThreadPage } from "./NewThreadPage.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

afterEach(() => {
  vi.mocked(toast).mockClear();
  history.replaceState(null, "", "/");
});

function show(client = new FakeClient(), wide = false) {
  client.on("modelsList", () => ({
    case: "models",
    value: {
      models: [
        { id: "opus", name: "Opus", isDefault: true },
        { id: "sonnet", name: "Sonnet" },
      ],
    },
  }));
  history.replaceState(null, "", "/p/p1/threads/new");
  renderScreen(<NewThreadPage project="p1" />, { client, wide, place: wide ? "pane" : "main" });
  return { client, user: userEvent.setup() };
}

const box = () => screen.getByRole("textbox", { name: "Message thread" });

test("an empty thread page: the capsule says New thread, the strip waits for a computer, the box has focus", async () => {
  show();
  expect(screen.getByTestId("thread-capsule").textContent).toBe("New thread");
  expect(within(screen.getByTestId("screen-strip")).getByText("Waiting for a computer")).toBeTruthy();
  expect(screen.getByRole("button", { name: "Open the Screen" })).toHaveProperty("disabled", true);
  expect(screen.getByTestId("model-capsule").textContent).toBe("Automatic");
  await waitFor(() => expect(document.activeElement).toBe(box()));
});

test("the first message starts a thread in the project and its page replaces this one", async () => {
  const c = new FakeClient().on("threadSpawn", () => ({
    case: "threadDetail",
    value: { thread: { id: "t9" } },
  }));
  const { client, user } = show(c);
  const before = history.length;
  await user.type(box(), "  Email the totals {Enter}");
  await waitFor(() => expect(location.pathname).toBe("/t/t9"));
  expect(client.sentOf("threadSpawn")).toEqual([
    { project: "p1", goal: "Email the totals", harness: "", model: "" },
  ]);
  expect(history.length).toBe(before);
});

test("the model capsule picks the agent and model the thread starts on", async () => {
  const c = new FakeClient().on("threadSpawn", () => ({
    case: "threadDetail",
    value: { thread: { id: "t9" } },
  }));
  const { client, user } = show(c);
  await user.click(screen.getByTestId("model-capsule"));
  await user.selectOptions(screen.getByLabelText("Agent"), "codex");
  await user.click(await screen.findByRole("button", { name: /Sonnet/ }));
  await user.type(box(), "Go{Enter}");
  await waitFor(() => expect(client.sentOf("threadSpawn")).toHaveLength(1));
  expect(client.sentOf("threadSpawn")[0]).toMatchObject({ harness: "codex", model: "sonnet" });
});

test("back with nothing typed leaves nothing", async () => {
  const { client, user } = show();
  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/p/p1/threads");
  expect(client.sent.filter((s) => s.kind !== "modelsList")).toEqual([]);
});

test("a refused start shows the broker's words and keeps what was written", async () => {
  const c = new FakeClient().fail("threadSpawn", "bad_request", "No computer can take it.");
  const { user } = show(c);
  await user.type(box(), "Go{Enter}");
  await waitFor(() => expect(toast).toHaveBeenCalledWith("No computer can take it."));
  expect(location.pathname).toBe("/p/p1/threads/new");
  expect(box()).toHaveProperty("value", "Go");
});

test("in the Mac's pane the threads button sits on the toolbar line", () => {
  show(new FakeClient(), true);
  expect(screen.getByTestId("open-threads")).toBeTruthy();
});
