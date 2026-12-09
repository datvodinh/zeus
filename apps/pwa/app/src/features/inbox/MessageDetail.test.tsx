import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { approvalVm } from "../../test/vm.ts";
import { MessageDetail } from "./MessageDetail.tsx";

const message = (over = {}) =>
  approvalVm({
    id: "a5",
    action: "peer_message",
    detail: "Please share the schema.\nIt is urgent.",
    fromThread: "t2",
    fromTitle: "Api",
    thread: "t1",
    threadTitle: "Docs",
    createdMs: Date.now(),
    ...over,
  });

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

function show(a = message(), client = new FakeClient(), held = false) {
  const onDone = vi.fn();
  renderScreen(
    <>
      <Toasts />
      <MessageDetail a={a} held={held} onDone={onDone} />
    </>,
    { client },
  );
  return { onDone, client };
}

test("shows the whole message, its first line as the headline, and who it is from and to", () => {
  show();
  expect(screen.getByTestId("message-text").textContent).toBe("Please share the schema.\nIt is urgent.");
  const hero = screen.getByTestId("action-hero");
  expect(hero.querySelector(".lab")?.textContent).toBe("Message");
  expect(hero.querySelector(".cmd")?.textContent).toBe("Please share the schema.");
  expect(hero.querySelector(".what")?.textContent).toBe("To Docs");
  expect(hero.querySelector(".meta")?.textContent).toBe("Site · from Api · now");
});

test.each([
  ["approve", { decision: "allow", scope: "once" }, "Allowed"],
  ["allow-conversation", { decision: "allow", scope: "conversation" }, "Allowed"],
  ["deny", { decision: "deny", scope: "once" }, "Denied"],
])("%s sends its decision, toasts and leaves the page", async (button, sent, word) => {
  const { onDone, client } = show();
  await userEvent.click(screen.getByTestId(button));
  await waitFor(() => expect(onDone).toHaveBeenCalledOnce());
  expect(client.sentOf("approvalResolve")).toEqual([{ id: "a5", ...sent }]);
  expect(screen.getByTestId("toast").textContent).toBe(word);
});

test("a refusal is shown and the page stays", async () => {
  const client = new FakeClient().fail("approvalResolve", "not_found", "That message is gone");
  const { onDone } = show(message(), client);
  await userEvent.click(screen.getByTestId("approve"));
  expect((await screen.findByTestId("approve-error")).textContent).toBe("That message is gone");
  expect(onDone).not.toHaveBeenCalled();
});

test.each([
  ["allowed", "Allowed"],
  ["denied", "Denied"],
  ["expired", "Expired"],
])("a %s message shows %s and no buttons", (status, word) => {
  show(message({ status }));
  expect(screen.getByTestId("decided").textContent).toBe(word);
  expect(screen.queryByTestId("approve")).toBeNull();
  expect(screen.queryByTestId("deny")).toBeNull();
});

test("From and To open their threads", async () => {
  const user = userEvent.setup();
  show();
  await user.click(screen.getByRole("button", { name: "Api" }));
  expect(location.pathname).toBe("/t/t2");
  await user.click(screen.getByRole("button", { name: "Docs" }));
  expect(location.pathname).toBe("/t/t1");
});
