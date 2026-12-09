import { stepUp } from "@app/client";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { pullVm } from "../../test/vm.ts";
import { MergeButton } from "./MergeButton.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  stepUp: vi.fn(() => Promise.resolve()),
}));

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

function show(pull = pullVm(), client = new FakeClient(), env = "dev") {
  const onMerged = vi.fn();
  renderScreen(
    <>
      <Toasts />
      <MergeButton pull={pull} onMerged={onMerged} />
    </>,
    { client, projects: [project({ env })] },
  );
  return { client, onMerged };
}
const mergeButton = () => screen.getByTestId<HTMLButtonElement>("merge");

test.each(["merged", "closed"])("a %s pull request has no merge button", (state) => {
  show(pullVm({ state }));
  expect(screen.queryByTestId("merge")).toBeNull();
});

test.each([
  ["a draft", { state: "draft" }],
  ["failing checks", { checks: "failed" }],
  ["running checks", { checks: "running" }],
])("merge waits on %s", (_, over) => {
  show(pullVm(over));
  expect(mergeButton().disabled).toBe(true);
});

test.each(["passed", "none", "unknown"])("merge is offered when checks are %s", (checks) => {
  show(pullVm({ checks }));
  expect(mergeButton().disabled).toBe(false);
});

test("merge asks once, naming the base, and then sends the head it showed", async () => {
  const { client, onMerged } = show();
  await userEvent.click(mergeButton());
  expect(client.sentOf("prMerge")).toEqual([]);
  expect(mergeButton().disabled).toBe(true);
  const confirm = screen.getByTestId("merge-confirm");
  expect(confirm.textContent).toBe("Merge into main");
  await userEvent.click(confirm);
  await waitFor(() => expect(onMerged).toHaveBeenCalledTimes(1));
  expect(client.sentOf("prMerge")).toEqual([
    { project: "p1", repo: "acme/site", number: 7, headSha: "abc1234" },
  ]);
  expect(stepUp).not.toHaveBeenCalled();
  expect(screen.queryByTestId("merge-confirm")).toBeNull();
  expect(mergeButton().disabled).toBe(false);
});

test("Escape takes the question back without merging", async () => {
  const { client } = show();
  await userEvent.click(mergeButton());
  fireEvent.keyDown(window, { key: "Enter" });
  expect(screen.getByTestId("merge-confirm")).toBeTruthy();
  fireEvent.keyDown(window, { key: "Escape" });
  expect(screen.queryByTestId("merge-confirm")).toBeNull();
  expect(client.sent).toEqual([]);
  expect(mergeButton().disabled).toBe(false);
});

test("a click outside the question takes it back", async () => {
  show();
  await userEvent.click(mergeButton());
  const dim = document.querySelector(".gdim");
  if (!dim) throw new Error("no dim layer");
  await userEvent.click(dim);
  expect(screen.queryByTestId("merge-confirm")).toBeNull();
});

test("a production project confirms with the passkey before it merges", async () => {
  const order: string[] = [];
  vi.mocked(stepUp).mockImplementation(() => {
    order.push("stepUp");
    return Promise.resolve();
  });
  const client = new FakeClient().on("prMerge", () => {
    order.push("prMerge");
    return undefined;
  });
  const { onMerged } = show(pullVm(), client, "prod");
  await userEvent.click(mergeButton());
  await userEvent.click(screen.getByTestId("merge-confirm"));
  await waitFor(() => expect(onMerged).toHaveBeenCalled());
  expect(order).toEqual(["stepUp", "prMerge"]);
});

test("a passkey that was not used stops the merge and says why", async () => {
  vi.mocked(stepUp).mockRejectedValue(new Error("No passkey was used"));
  const { client, onMerged } = show(pullVm(), new FakeClient(), "prod");
  await userEvent.click(mergeButton());
  await userEvent.click(screen.getByTestId("merge-confirm"));
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("No passkey was used"));
  expect(client.sentOf("prMerge")).toEqual([]);
  expect(onMerged).not.toHaveBeenCalled();
});

test("a refused merge shows the broker's words and offers merge again", async () => {
  const client = new FakeClient().fail("prMerge", "failed_precondition", "The branch moved");
  const { onMerged } = show(pullVm(), client);
  await userEvent.click(mergeButton());
  await userEvent.click(screen.getByTestId("merge-confirm"));
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("The branch moved"));
  expect(onMerged).not.toHaveBeenCalled();
  expect(mergeButton().disabled).toBe(false);
});
