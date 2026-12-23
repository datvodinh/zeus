import type { PullVm } from "@app/client";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { clearLater } from "../../lib/later.ts";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { pullVm } from "../../test/vm.ts";
import { MergeButton, useMerge } from "./MergeButton.tsx";

beforeEach(() => localStorage.setItem("e2eUndoSeconds", "0.01"));
afterEach(() => clearLater());

function Merge({ pull, onMerged }: { pull: PullVm; onMerged: () => void }) {
  const merge = useMerge(pull, onMerged);
  return (
    <>
      {merge.stage !== "none" && <MergeButton pull={pull} {...merge} />}
      <output data-testid="toast">{useToast()?.text}</output>
    </>
  );
}

function show(pull = pullVm(), client = new FakeClient()) {
  const onMerged = vi.fn();
  renderScreen(<Merge pull={pull} onMerged={onMerged} />, { client });
  return { client, onMerged };
}
const merge = () => screen.queryByTestId<HTMLButtonElement>("merge");

test.each(["merged", "closed"])("a %s pull request has no merge button", (state) => {
  show(pullVm({ state }));
  expect(merge()).toBeNull();
});

test.each([
  ["a draft", { state: "draft" }, true],
  ["failing checks", { checks: "failed" }, true],
  ["running checks", { checks: "running" }, true],
  ["passed checks", { checks: "passed" }, false],
  ["no checks", { checks: "none" }, false],
  ["checks nobody may read", { checks: "unknown" }, false],
])("with %s it waits: %s", (_, over, waits) => {
  show(pullVm(over));
  expect(merge()?.disabled).toBe(waits);
});

test("a refused merge says the broker's words and offers merge again", async () => {
  const client = new FakeClient().fail("prMerge", "failed_precondition", "The branch moved");
  const { onMerged } = show(pullVm(), client);
  await userEvent.click(merge() as HTMLElement);
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("The branch moved"));
  expect(onMerged).not.toHaveBeenCalled();
  expect(merge()?.textContent).toBe("Merge");
  expect(merge()?.disabled).toBe(false);
});

test("a pull request merged on GitHub while Undo still shows is not merged again", async () => {
  localStorage.setItem("e2eUndoSeconds", "60");
  vi.useFakeTimers({ shouldAdvanceTime: true });
  const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
  const { client } = show();
  await user.click(merge() as HTMLElement);
  const { client: other } = show(pullVm({ state: "merged" }));
  await act(() => vi.advanceTimersByTimeAsync(61_000));
  expect([...client.sentOf("prMerge"), ...other.sentOf("prMerge")]).toEqual([]);
  vi.useRealTimers();
});
