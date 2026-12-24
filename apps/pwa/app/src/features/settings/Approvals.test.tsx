import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { clearLater } from "../../lib/later.ts";
import { hideToast, takeToastAction } from "../../lib/toast.ts";
import { at } from "../../test/controlKit.ts";
import { renderScreen } from "../../test/render.tsx";
import { settingsClient } from "../../test/settingsKit.ts";
import { Approvals } from "./Approvals.tsx";

type Rule = { id: string; pattern: string; harness?: string; expiresMs?: bigint };

afterEach(() => {
  clearLater();
  hideToast();
  localStorage.clear();
  vi.useRealTimers();
});

function show(rules: Rule[]) {
  let list = rules;
  const client = settingsClient()
    .on("ruleList", () => ({ case: "rules", value: { rules: list } }))
    .on("ruleDelete", ({ id }: { id: string }) => {
      list = list.filter((r) => r.id !== id);
      return undefined;
    });
  renderScreen(<Approvals />, { client });
  return client;
}

test("a rule says whose it is and how long it has left", async () => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(at(2026, 3, 10, 12));
  show([
    { id: "r1", pattern: "npm test", harness: "codex", expiresMs: BigInt(at(2026, 3, 12, 13)) },
    { id: "r2", pattern: "git status" },
    { id: "r3", pattern: "ls", harness: "mine", expiresMs: BigInt(at(2026, 3, 1)) },
    { id: "r4", pattern: "pwd", expiresMs: BigInt(at(2026, 3, 10, 18)) },
  ]);
  const rows = await screen.findAllByTestId("rule");
  expect(rows.map((r) => r.textContent)).toEqual([
    "npm testCodex, 3 days left",
    "git statusNo end",
    "lsmine, 0 days left",
    "pwd1 day left",
  ]);
});

test("a deleted rule goes at once and is told to the broker only when Undo is gone", async () => {
  localStorage.setItem("e2eUndoSeconds", "60");
  const client = show([{ id: "r1", pattern: "npm test" }]);
  await userEvent.click(await screen.findByRole("button", { name: "Delete npm test" }));
  expect(screen.queryByTestId("rule")).toBeNull();
  expect(screen.getByText("Nothing yet")).toBeTruthy();
  takeToastAction();
  expect((await screen.findByTestId("rule")).textContent).toContain("npm test");
  expect(client.sentOf("ruleDelete")).toEqual([]);

  localStorage.setItem("e2eUndoSeconds", "0.01");
  await userEvent.click(screen.getByTestId("delete-rule"));
  await waitFor(() => expect(client.sentOf("ruleDelete")).toMatchObject([{ id: "r1" }]));
});
