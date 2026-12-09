import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { approvalVm } from "../../test/vm.ts";
import { RuleSheet } from "./RuleSheet.tsx";

afterEach(() => {
  vi.useRealTimers();
});

const pattern = () => screen.getByRole<HTMLInputElement>("textbox", { name: "Pattern" });
const save = () => screen.getByRole<HTMLButtonElement>("button", { name: "Save and Approve" });

test.each([
  ["shell", "git push origin main --force", "git push origin*"],
  ["push", "git push origin main", "git push origin*"],
  ["network", "api.example.com", "api.example.com"],
  ["file_write", "/etc/hosts", "/etc/hosts"],
])("a %s approval for %j starts with the pattern %j", (action, detail, want) => {
  renderScreen(<RuleSheet a={approvalVm({ action, detail })} onClose={() => {}} onSaved={() => {}} />);
  expect(pattern().value).toBe(want);
});

test("saving sends an always rule with the approval's action, agent, environment and a 30 day expiry", async () => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(1_000_000);
  const onSaved = vi.fn();
  const a = approvalVm({ id: "a7", action: "shell", detail: "npm test", harness: "codex", env: "staging" });
  const c = renderScreen(<RuleSheet a={a} onClose={() => {}} onSaved={onSaved} />);
  await userEvent.click(save());
  await waitFor(() => expect(onSaved).toHaveBeenCalledOnce());
  expect(c.sentOf("approvalResolve")).toEqual([
    {
      id: "a7",
      decision: "allow",
      scope: "always",
      rule: {
        id: "",
        pattern: "npm test*",
        action: "shell",
        harness: "codex",
        env: "staging",
        project: "p1",
        expiresMs: BigInt(1_000_000 + 30 * 86_400_000),
        createdBy: "",
        createdMs: 0n,
      },
    },
  ]);
});

test("the edited pattern is trimmed, and agent, environment and Never are sent as picked", async () => {
  const user = userEvent.setup();
  const a = approvalVm({ action: "network", detail: "api.example.com", harness: "my-agent", env: "prod" });
  const c = renderScreen(<RuleSheet a={a} onClose={() => {}} onSaved={() => {}} />);
  const agent = screen.getByRole<HTMLSelectElement>("combobox", { name: "Agent" });
  expect([...agent.options].map((o) => o.textContent)).toEqual([
    "my-agent",
    "Claude Code",
    "Codex",
    "OpenCode",
    "Computer Use",
  ]);
  expect(screen.getByRole<HTMLSelectElement>("combobox", { name: "Environment" }).value).toBe("dev");
  await user.clear(pattern());
  await user.type(pattern(), "  *.example.com ");
  await user.selectOptions(agent, "codex");
  await user.selectOptions(screen.getByRole("combobox", { name: "Environment" }), "staging");
  await user.selectOptions(screen.getByTestId("rule-expires"), "0");
  await user.click(save());
  await waitFor(() => expect(c.sentOf("approvalResolve")).toHaveLength(1));
  expect(c.sentOf("approvalResolve")[0].rule).toMatchObject({
    pattern: "*.example.com",
    harness: "codex",
    env: "staging",
    expiresMs: 0n,
  });
});

test("an approval without an agent offers the known agents only", () => {
  renderScreen(<RuleSheet a={approvalVm({ harness: "" })} onClose={() => {}} onSaved={() => {}} />);
  const agent = screen.getByRole<HTMLSelectElement>("combobox", { name: "Agent" });
  expect([...agent.options].map((o) => o.value)).toEqual([
    "claude-code",
    "codex",
    "opencode",
    "computer-use",
  ]);
});

test("an empty pattern cannot be saved", async () => {
  const user = userEvent.setup();
  const c = renderScreen(<RuleSheet a={approvalVm()} onClose={() => {}} onSaved={() => {}} />);
  await user.clear(pattern());
  await user.type(pattern(), "   ");
  expect(save().disabled).toBe(true);
  await user.click(save());
  expect(c.sent).toEqual([]);
});

test("a refusal is shown in the sheet and it stays open", async () => {
  const onSaved = vi.fn();
  const client = new FakeClient().fail("approvalResolve", "not_found", "That approval is gone");
  renderScreen(<RuleSheet a={approvalVm()} onClose={() => {}} onSaved={onSaved} />, { client });
  await userEvent.click(save());
  await screen.findByText("That approval is gone");
  expect(onSaved).not.toHaveBeenCalled();
});

test("Cancel closes without sending", async () => {
  const onClose = vi.fn();
  const c = renderScreen(<RuleSheet a={approvalVm()} onClose={onClose} onSaved={() => {}} />);
  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(onClose).toHaveBeenCalledOnce();
  expect(c.sent).toEqual([]);
});
