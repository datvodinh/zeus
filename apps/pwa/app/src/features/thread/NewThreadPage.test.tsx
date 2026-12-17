import { screen, waitFor } from "@testing-library/react";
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
